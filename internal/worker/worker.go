package worker

import (
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"gowatch/internal/metrics"
	"gowatch/internal/model"
	"gowatch/internal/netguard"
	"gowatch/internal/result"
)

const maxProbeBodyBytes int64 = 1 << 20

var probeHTTPClient = netguard.NewHTTPClient(0)

type TargetSource interface {
	ListTargets(ctx context.Context, enabledOnly bool) ([]model.Target, error)
	GetTarget(ctx context.Context, id int64) (model.Target, error)
}

type TargetEventType string

const (
	TargetCreated  TargetEventType = "created"
	TargetUpdated  TargetEventType = "updated"
	TargetDeleted  TargetEventType = "deleted"
	TargetEnabled  TargetEventType = "enabled"
	TargetDisabled TargetEventType = "disabled"
)

type TargetEvent struct {
	Type     TargetEventType
	TargetID int64
}

type TargetEventPublisher struct {
	events  chan<- TargetEvent
	metrics *metrics.Counters
}

type ProbeFunc func(context.Context, model.Target) model.ProbeResult

type Supervisor struct {
	source  TargetSource
	refresh time.Duration
	probe   ProbeFunc
	metrics *metrics.Counters

	mu       sync.Mutex
	running  bool
	runtimes map[int64]*targetRuntime
}

type targetRuntime struct {
	target    model.Target
	cancel    context.CancelFunc
	done      chan struct{}
	startedAt time.Time

	lastProbeAt time.Time
	lastResult  model.ProbeResult
	probeCount  uint64
	successes   uint64
	failures    uint64
	lastError   string
}

type SupervisorSnapshot struct {
	ActiveTargets int                     `json:"active_targets"`
	Jobs          map[string]JobSnapshot  `json:"jobs"`
	Targets       []TargetRuntimeSnapshot `json:"targets"`
}

type JobSnapshot struct {
	Job           string `json:"job"`
	ActiveTargets int    `json:"active_targets"`
}

type TargetRuntimeSnapshot struct {
	TargetID     int64     `json:"target_id"`
	TargetJob    string    `json:"target_job"`
	TargetName   string    `json:"target_name"`
	URL          string    `json:"url"`
	Method       string    `json:"method"`
	TimeoutMS    int       `json:"timeout_ms"`
	IntervalSec  int       `json:"interval_sec"`
	StartedAt    time.Time `json:"started_at"`
	LastProbeAt  time.Time `json:"last_probe_at,omitempty"`
	LastSuccess  bool      `json:"last_success"`
	LastStatus   int       `json:"last_status"`
	LastLatency  int64     `json:"last_latency_ms"`
	LastError    string    `json:"last_error,omitempty"`
	ProbeCount   uint64    `json:"probe_count"`
	SuccessCount uint64    `json:"success_count"`
	FailureCount uint64    `json:"failure_count"`
}

func NewSupervisor(source TargetSource, refresh time.Duration, counters ...*metrics.Counters) *Supervisor {
	if refresh <= 0 {
		refresh = time.Second
	}
	var m *metrics.Counters
	if len(counters) > 0 {
		m = counters[0]
	}
	return &Supervisor{
		source:   source,
		refresh:  refresh,
		probe:    Probe,
		metrics:  m,
		running:  true,
		runtimes: make(map[int64]*targetRuntime),
	}
}

func NewProbeFunc(allowPrivateTargets bool) ProbeFunc {
	client := netguard.NewHTTPClientWithOptions(0, allowPrivateTargets)
	return func(ctx context.Context, target model.Target) model.ProbeResult {
		return probeWithClient(ctx, target, client)
	}
}

func NewTargetEventPublisher(events chan<- TargetEvent, counters ...*metrics.Counters) TargetEventPublisher {
	var m *metrics.Counters
	if len(counters) > 0 {
		m = counters[0]
	}
	return TargetEventPublisher{events: events, metrics: m}
}

func (p TargetEventPublisher) PublishTargetEvent(eventType string, targetID int64) {
	if p.events == nil || targetID <= 0 {
		return
	}
	event := TargetEvent{Type: TargetEventType(eventType), TargetID: targetID}
	select {
	case p.events <- event:
		if p.metrics != nil {
			p.metrics.IncTargetEventPublished()
		}
	default:
		if p.metrics != nil {
			p.metrics.IncTargetEventDropped()
		}
		log.Printf("target event dropped type=%s target_id=%d: event queue full", event.Type, event.TargetID)
	}
}

func (s *Supervisor) WithProbe(probe ProbeFunc) *Supervisor {
	if probe != nil {
		s.probe = probe
	}
	return s
}

func (s *Supervisor) Run(ctx context.Context, results chan<- model.ProbeResult) {
	s.RunWithEvents(ctx, results, nil)
}

func (s *Supervisor) RunWithEvents(ctx context.Context, results chan<- model.ProbeResult, events <-chan TargetEvent) {
	ticker := time.NewTicker(s.refresh)
	defer ticker.Stop()
	defer s.stopAll()

	if s.IsRunning() {
		if err := s.Reconcile(ctx, results); err != nil {
			if s.metrics != nil {
				s.metrics.IncSupervisorReconcileFailure()
			}
			log.Printf("worker supervisor initial reconcile failed: %v", err)
		}
	} else {
		log.Printf("worker supervisor initial reconcile skipped: system is stopped")
	}

	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			if err := s.ApplyTargetEvent(ctx, event, results); err != nil {
				if s.metrics != nil {
					s.metrics.IncTargetEventFailed()
				}
				log.Printf("worker supervisor apply event failed type=%s target_id=%d: %v", event.Type, event.TargetID, err)
			}
		case <-ticker.C:
			if err := s.Reconcile(ctx, results); err != nil {
				if s.metrics != nil {
					s.metrics.IncSupervisorReconcileFailure()
				}
				log.Printf("worker supervisor fallback reconcile failed: %v", err)
			}
		}
	}
}

func (s *Supervisor) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *Supervisor) SetRunning(ctx context.Context, running bool, results chan<- model.ProbeResult) error {
	s.mu.Lock()
	changed := s.running != running
	s.running = running
	s.mu.Unlock()

	if !running {
		s.stopAll()
		if changed {
			log.Printf("worker supervisor system stopped")
		}
		return nil
	}
	if changed {
		log.Printf("worker supervisor system started")
	}
	return s.Reconcile(ctx, results)
}

func (s *Supervisor) ApplyTargetEvent(ctx context.Context, event TargetEvent, results chan<- model.ProbeResult) error {
	if event.TargetID <= 0 {
		return nil
	}
	if s.metrics != nil {
		s.metrics.IncTargetEventApplied()
	}
	if !s.IsRunning() {
		switch event.Type {
		case TargetDisabled, TargetDeleted:
			s.stopTarget(event.TargetID)
		}
		return nil
	}
	switch event.Type {
	case TargetDisabled, TargetDeleted:
		s.stopTarget(event.TargetID)
		return nil
	case TargetCreated, TargetUpdated, TargetEnabled, "":
		target, err := s.source.GetTarget(ctx, event.TargetID)
		if err != nil {
			if isTargetNotFound(err) {
				s.stopTarget(event.TargetID)
				return nil
			}
			return err
		}
		target = normalizeTarget(target)
		if !target.Enabled {
			s.stopTarget(target.ID)
			return nil
		}
		s.upsertTarget(ctx, target, results)
		return nil
	default:
		return nil
	}
}

func (s *Supervisor) Reconcile(ctx context.Context, results chan<- model.ProbeResult) error {
	if s.metrics != nil {
		s.metrics.IncSupervisorReconcile()
	}
	if !s.IsRunning() {
		s.stopAll()
		return nil
	}
	targets, err := s.source.ListTargets(ctx, true)
	if err != nil {
		return err
	}

	seen := make(map[int64]model.Target, len(targets))
	for _, t := range targets {
		t = normalizeTarget(t)
		seen[t.ID] = t
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for id, rt := range s.runtimes {
		t, ok := seen[id]
		if !ok || !sameRuntimeTarget(rt.target, t) {
			rt.cancel()
			delete(s.runtimes, id)
		}
	}
	for id, t := range seen {
		if _, ok := s.runtimes[id]; ok {
			continue
		}
		s.startTargetLocked(ctx, t, results)
	}
	return nil
}

func (s *Supervisor) upsertTarget(ctx context.Context, target model.Target, results chan<- model.ProbeResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rt, ok := s.runtimes[target.ID]; ok {
		if sameRuntimeTarget(rt.target, target) {
			return
		}
		rt.cancel()
		delete(s.runtimes, target.ID)
	}
	s.startTargetLocked(ctx, target, results)
}

func (s *Supervisor) stopTarget(id int64) {
	s.mu.Lock()
	if rt, ok := s.runtimes[id]; ok {
		rt.cancel()
		delete(s.runtimes, id)
		s.mu.Unlock()
		<-rt.done
		if s.metrics != nil {
			s.metrics.IncSupervisorStoppedTarget()
		}
		log.Printf("worker supervisor stopped target_id=%d job=%s target_name=%s", rt.target.ID, rt.target.Job, rt.target.Name)
		return
	}
	s.mu.Unlock()
}

func (s *Supervisor) startTargetLocked(ctx context.Context, target model.Target, results chan<- model.ProbeResult) {
	targetCtx, cancel := context.WithCancel(ctx)
	rt := &targetRuntime{target: target, cancel: cancel, done: make(chan struct{}), startedAt: time.Now()}
	s.runtimes[target.ID] = rt
	if s.metrics != nil {
		s.metrics.IncSupervisorStartedTarget()
	}
	go func() {
		defer close(rt.done)
		s.runTarget(targetCtx, rt, results)
	}()
	log.Printf("worker supervisor started target_id=%d job=%s target_name=%s interval_sec=%d", target.ID, target.Job, target.Name, target.IntervalSec)
}

func (s *Supervisor) stopAll() {
	s.mu.Lock()
	runtimes := make([]*targetRuntime, 0, len(s.runtimes))
	for id, rt := range s.runtimes {
		rt.cancel()
		delete(s.runtimes, id)
		runtimes = append(runtimes, rt)
		if s.metrics != nil {
			s.metrics.IncSupervisorStoppedTarget()
		}
	}
	s.mu.Unlock()

	for _, rt := range runtimes {
		<-rt.done
	}
}

func (s *Supervisor) runTarget(ctx context.Context, rt *targetRuntime, results chan<- model.ProbeResult) {
	target := rt.target
	if !wait(ctx, initialJitter(target)) {
		return
	}

	for {
		r := s.probe(ctx, target)
		if ctx.Err() != nil {
			return
		}
		s.recordProbe(rt, r)
		select {
		case results <- r:
		case <-ctx.Done():
			return
		default:
			if s.metrics != nil {
				s.metrics.IncWorkerDroppedResult()
			}
			log.Printf("worker supervisor dropped result target_id=%d job=%s target_name=%s: result queue full", target.ID, target.Job, target.Name)
		}

		if !wait(ctx, time.Duration(target.IntervalSec)*time.Second) {
			return
		}
	}
}

func (s *Supervisor) recordProbe(rt *targetRuntime, r model.ProbeResult) {
	s.mu.Lock()
	rt.lastProbeAt = r.CheckedAt
	rt.lastResult = r
	rt.probeCount++
	if r.Success {
		rt.successes++
		rt.lastError = ""
		if s.metrics != nil {
			s.metrics.IncProbeSuccess()
		}
	} else {
		rt.failures++
		rt.lastError = r.ErrorMsg
		if s.metrics != nil {
			s.metrics.IncProbeFailure()
		}
	}
	s.mu.Unlock()
}

func (s *Supervisor) Snapshot() SupervisorSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot := SupervisorSnapshot{
		ActiveTargets: len(s.runtimes),
		Jobs:          make(map[string]JobSnapshot),
		Targets:       make([]TargetRuntimeSnapshot, 0, len(s.runtimes)),
	}
	for _, rt := range s.runtimes {
		job := normalizeJob(rt.target.Job)
		j := snapshot.Jobs[job]
		j.Job = job
		j.ActiveTargets++
		snapshot.Jobs[job] = j
		snapshot.Targets = append(snapshot.Targets, TargetRuntimeSnapshot{
			TargetID:     rt.target.ID,
			TargetJob:    job,
			TargetName:   rt.target.Name,
			URL:          rt.target.URL,
			Method:       rt.target.Method,
			TimeoutMS:    rt.target.TimeoutMS,
			IntervalSec:  rt.target.IntervalSec,
			StartedAt:    rt.startedAt,
			LastProbeAt:  rt.lastProbeAt,
			LastSuccess:  rt.lastResult.Success,
			LastStatus:   rt.lastResult.StatusCode,
			LastLatency:  rt.lastResult.LatencyMS,
			LastError:    rt.lastError,
			ProbeCount:   rt.probeCount,
			SuccessCount: rt.successes,
			FailureCount: rt.failures,
		})
	}
	return snapshot
}

func isTargetNotFound(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "not found")
}

func wait(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		select {
		case <-ctx.Done():
			return false
		default:
			return true
		}
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func normalizeTarget(t model.Target) model.Target {
	t.Job = normalizeJob(t.Job)
	if t.Method == "" {
		t.Method = http.MethodGet
	}
	if t.TimeoutMS <= 0 {
		t.TimeoutMS = 2000
	}
	if t.IntervalSec <= 0 {
		t.IntervalSec = 10
	}
	return t
}

func sameRuntimeTarget(a, b model.Target) bool {
	return a.ID == b.ID &&
		a.Job == b.Job &&
		a.Name == b.Name &&
		a.URL == b.URL &&
		a.Method == b.Method &&
		a.TimeoutMS == b.TimeoutMS &&
		a.IntervalSec == b.IntervalSec &&
		a.Enabled == b.Enabled
}

func initialJitter(t model.Target) time.Duration {
	if t.IntervalSec <= 1 {
		return 0
	}
	return time.Duration(t.ID%int64(t.IntervalSec)) * time.Second
}

func normalizeJob(job string) string {
	job = strings.TrimSpace(job)
	if job == "" {
		return "default"
	}
	return job
}

func Probe(parent context.Context, target model.Target) model.ProbeResult {
	return probeWithClient(parent, target, probeHTTPClient)
}

func probeWithClient(parent context.Context, target model.Target, client *http.Client) model.ProbeResult {
	timeout := time.Duration(target.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	method := strings.ToUpper(strings.TrimSpace(target.Method))
	if method == "" {
		method = http.MethodGet
	}

	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, method, target.URL, nil)
	if err != nil {
		return result.FromHTTP(target, 0, time.Since(start), err, time.Now())
	}

	resp, err := client.Do(req)
	latency := time.Since(start)
	checkedAt := time.Now()
	if err != nil {
		return result.FromHTTP(target, 0, latency, err, checkedAt)
	}
	defer resp.Body.Close()
	_, _ = io.CopyN(io.Discard, resp.Body, maxProbeBodyBytes)

	return result.FromHTTP(target, resp.StatusCode, latency, nil, checkedAt)
}
