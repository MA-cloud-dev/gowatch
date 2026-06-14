package target

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"gowatch/internal/model"
)

type Store interface {
	CreateTarget(ctx context.Context, target model.Target) (model.Target, error)
	ListTargets(ctx context.Context, enabledOnly bool) ([]model.Target, error)
	GetTarget(ctx context.Context, id int64) (model.Target, error)
	UpdateTarget(ctx context.Context, target model.Target) (model.Target, error)
	DeleteTarget(ctx context.Context, id int64) error
	SetTargetEnabled(ctx context.Context, id int64, enabled bool) error
	SetJobEnabled(ctx context.Context, job string, enabled bool) ([]int64, error)
	DeleteJob(ctx context.Context, job string) ([]int64, error)
	GetSystemState(ctx context.Context) (model.SystemState, error)
	SetSystemRunning(ctx context.Context, running bool) (model.SystemState, error)
	ListWindowResults(ctx context.Context, since time.Time) ([]model.ProbeResult, error)
	ListTargetWindowResults(ctx context.Context, targetID int64, since time.Time, limit int) ([]model.ProbeResult, error)
	ListServiceWindowResults(ctx context.Context, job string, since time.Time) ([]model.ProbeResult, error)
	ListAlerts(ctx context.Context, filter model.AlertFilter) ([]model.Alert, error)
	ListAlertEvents(ctx context.Context, filter model.AlertEventFilter) ([]model.AlertEvent, error)
}

const (
	EventCreated  = "created"
	EventUpdated  = "updated"
	EventDeleted  = "deleted"
	EventEnabled  = "enabled"
	EventDisabled = "disabled"

	minTargetTimeoutMS = 50
	maxTargetTimeoutMS = 60000
	minTargetInterval  = 1
	maxTargetInterval  = 86400
	maxQueryWindow     = 24 * time.Hour
)

type EventPublisher interface {
	PublishTargetEvent(eventType string, targetID int64)
}

type StreamPublisher interface {
	Publish(eventType string, payload any)
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type API struct {
	store           Store
	events          EventPublisher
	stream          StreamPublisher
	runtimeTargets  func() any
	runtimeJobs     func() any
	metricsSnapshot func() any
	systemRuntime   func(context.Context, bool) error
}

func NewAPI(store Store) *API {
	return &API{store: store}
}

func NewAPIWithEvents(store Store, events EventPublisher) *API {
	return &API{store: store, events: events}
}

func (a *API) WithRuntimeSnapshots(targets func() any, jobs func() any) *API {
	a.runtimeTargets = targets
	a.runtimeJobs = jobs
	return a
}

func (a *API) WithMetricsSnapshot(snapshot func() any) *API {
	a.metricsSnapshot = snapshot
	return a
}

func (a *API) WithSystemRuntime(setRunning func(context.Context, bool) error) *API {
	a.systemRuntime = setRunning
	return a
}

func (a *API) WithEventStream(stream StreamPublisher) *API {
	a.stream = stream
	return a
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.healthz)
	mux.HandleFunc("GET /api/targets", a.listTargets)
	mux.HandleFunc("POST /api/targets", a.createTarget)
	mux.HandleFunc("GET /api/targets/{id}", a.getTarget)
	mux.HandleFunc("PATCH /api/targets/{id}", a.updateTarget)
	mux.HandleFunc("DELETE /api/targets/{id}", a.deleteTarget)
	mux.HandleFunc("PATCH /api/targets/{id}/enabled", a.setEnabled)
	mux.HandleFunc("PATCH /api/jobs/{job}/enabled", a.setJobEnabled)
	mux.HandleFunc("DELETE /api/jobs/{job}", a.deleteJob)
	mux.HandleFunc("GET /api/alerts", a.listAlerts)
	mux.HandleFunc("GET /api/alert-events", a.listAlertEvents)
	mux.HandleFunc("GET /api/dashboard/overview", a.dashboardOverview)
	mux.HandleFunc("GET /api/dashboard/services", a.dashboardServices)
	mux.HandleFunc("GET /api/stats/overview", a.overviewStats)
	mux.HandleFunc("GET /api/stats/jobs", a.jobStats)
	mux.HandleFunc("GET /api/stats/targets/{id}/series", a.targetSeries)
	mux.HandleFunc("GET /api/events", a.eventsStream)
	mux.HandleFunc("GET /api/runtime/targets", a.runtimeTargetsSnapshot)
	mux.HandleFunc("GET /api/runtime/jobs", a.runtimeJobsSnapshot)
	mux.HandleFunc("GET /api/metrics", a.metrics)
	mux.HandleFunc("GET /api/system/status", a.systemStatus)
	mux.HandleFunc("POST /api/system/start", a.systemStart)
	mux.HandleFunc("POST /api/system/stop", a.systemStop)
	return mux
}

func (a *API) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) listTargets(w http.ResponseWriter, r *http.Request) {
	enabledOnly := r.URL.Query().Get("enabled") == "true"
	jobFilter := strings.TrimSpace(r.URL.Query().Get("job"))
	limit := parseOptionalLimit(r.URL.Query().Get("limit"))
	targets, err := a.store.ListTargets(r.Context(), enabledOnly)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if jobFilter != "" {
		filtered := targets[:0]
		for _, target := range targets {
			if target.Job == jobFilter {
				filtered = append(filtered, target)
			}
		}
		targets = filtered
	}
	if limit > 0 && len(targets) > limit {
		targets = targets[:limit]
	}
	writeJSON(w, http.StatusOK, targets)
}

func (a *API) getTarget(w http.ResponseWriter, r *http.Request) {
	id, err := parseTargetIDValue(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	target, err := a.store.GetTarget(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, target)
}

type createTargetRequest struct {
	Job         string `json:"job"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Method      string `json:"method"`
	TimeoutMS   int    `json:"timeout_ms"`
	IntervalSec int    `json:"interval_sec"`
	Enabled     *bool  `json:"enabled"`
}

func (a *API) createTarget(w http.ResponseWriter, r *http.Request) {
	var req createTargetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}

	target, err := normalizeCreateRequest(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := a.store.CreateTarget(r.Context(), target)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	a.publish(EventCreated, created.ID)
	a.publishStream("target.changed", map[string]any{"event": EventCreated, "target": created})
	writeJSON(w, http.StatusCreated, created)
}

type updateTargetRequest struct {
	Job         *string `json:"job"`
	Name        *string `json:"name"`
	URL         *string `json:"url"`
	Method      *string `json:"method"`
	TimeoutMS   *int    `json:"timeout_ms"`
	IntervalSec *int    `json:"interval_sec"`
	Enabled     *bool   `json:"enabled"`
}

func (a *API) updateTarget(w http.ResponseWriter, r *http.Request) {
	id, err := parseTargetIDValue(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	current, err := a.store.GetTarget(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}

	var req updateTargetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}
	updated, err := applyUpdateRequest(current, req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	updated, err = a.store.UpdateTarget(r.Context(), updated)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	a.publish(EventUpdated, updated.ID)
	a.publishStream("target.changed", map[string]any{"event": EventUpdated, "target": updated})
	writeJSON(w, http.StatusOK, updated)
}

func (a *API) deleteTarget(w http.ResponseWriter, r *http.Request) {
	id, err := parseTargetIDValue(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := a.store.DeleteTarget(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	a.publish(EventDeleted, id)
	a.publishStream("target.changed", map[string]any{"event": EventDeleted, "target_id": id})
	w.WriteHeader(http.StatusNoContent)
}

type setEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

func (a *API) setEnabled(w http.ResponseWriter, r *http.Request) {
	id, err := parseTargetIDValue(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req setEnabledRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}

	if err := a.store.SetTargetEnabled(r.Context(), id, req.Enabled); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if req.Enabled {
		a.publish(EventEnabled, id)
	} else {
		a.publish(EventDisabled, id)
	}
	a.publishStream("target.changed", map[string]any{"event": eventForEnabled(req.Enabled), "target_id": id, "enabled": req.Enabled})
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "enabled": req.Enabled})
}

func (a *API) setJobEnabled(w http.ResponseWriter, r *http.Request) {
	job, err := parseJobValue(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req setEnabledRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}
	ids, err := a.store.SetJobEnabled(r.Context(), job, req.Enabled)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	eventType := eventForEnabled(req.Enabled)
	for _, id := range ids {
		a.publish(eventType, id)
	}
	a.publishStream("target.changed", map[string]any{"event": eventType, "job": job, "target_ids": ids, "enabled": req.Enabled})
	writeJSON(w, http.StatusOK, map[string]any{"job": job, "enabled": req.Enabled, "affected_target_ids": ids, "affected_count": len(ids)})
}

func (a *API) deleteJob(w http.ResponseWriter, r *http.Request) {
	job, err := parseJobValue(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	ids, err := a.store.DeleteJob(r.Context(), job)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	for _, id := range ids {
		a.publish(EventDeleted, id)
	}
	a.publishStream("target.changed", map[string]any{"event": EventDeleted, "job": job, "target_ids": ids})
	writeJSON(w, http.StatusOK, map[string]any{"job": job, "affected_target_ids": ids, "affected_count": len(ids)})
}

func (a *API) listAlerts(w http.ResponseWriter, r *http.Request) {
	filter, err := parseAlertFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	alerts, err := a.store.ListAlerts(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, alerts)
}

func (a *API) listAlertEvents(w http.ResponseWriter, r *http.Request) {
	filter, err := parseAlertEventFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	events, err := a.store.ListAlertEvents(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (a *API) dashboardOverview(w http.ResponseWriter, r *http.Request) {
	window, err := parseWindowParam(r.URL.Query().Get("window"), time.Minute)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	now := time.Now()
	since := now.Add(-window)
	targets, err := a.store.ListTargets(r.Context(), false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	results, err := a.store.ListWindowResults(r.Context(), since)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	alerts, err := a.store.ListAlerts(r.Context(), model.AlertFilter{Since: since, Limit: 1000})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	alertEvents, err := a.store.ListAlertEvents(r.Context(), model.AlertEventFilter{Since: since, Limit: 20})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	activeTotal, activeByJob := a.activeRuntimeCounts()
	stats := buildOverviewStats(targets, results, alerts, window, activeTotal)
	services := buildServiceSummaries(targets, results, alerts, activeByJob)
	sortServicesByRisk(services)
	if len(services) > 8 {
		services = services[:8]
	}
	queueLen, queueCapacity := a.resultQueueSnapshot()
	writeJSON(w, http.StatusOK, model.DashboardOverview{
		WindowSeconds:       int64(window.Seconds()),
		GeneratedAt:         now,
		Stats:               stats,
		ResultQueueLen:      queueLen,
		ResultQueueCapacity: queueCapacity,
		TopServices:         services,
		Trend:               buildDashboardTrend(window, dashboardTrendStep(window), results),
		RecentAlertEvents:   alertEvents,
	})
}

func (a *API) dashboardServices(w http.ResponseWriter, r *http.Request) {
	window, err := parseWindowParam(r.URL.Query().Get("window"), time.Minute)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	now := time.Now()
	since := now.Add(-window)
	targets, err := a.store.ListTargets(r.Context(), false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	results, err := a.store.ListWindowResults(r.Context(), since)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	alerts, err := a.store.ListAlerts(r.Context(), model.AlertFilter{Since: since, Limit: 1000})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	_, activeByJob := a.activeRuntimeCounts()
	services := buildServiceSummaries(targets, results, alerts, activeByJob)
	sort.Slice(services, func(i, j int) bool { return services[i].Job < services[j].Job })

	selectedJob := strings.TrimSpace(r.URL.Query().Get("job"))
	if selectedJob == "" && len(services) > 0 {
		selectedJob = defaultServiceJob(services)
	}
	jobTargets := filterTargetsByJob(targets, selectedJob)
	instances := buildInstanceSummaries(jobTargets, a.runtimeTargetSnapshots(), results)

	var selectedInstance *model.InstanceSummary
	var points []model.InstanceProbePoint
	targetID := parseOptionalID(r.URL.Query().Get("target_id"))
	if targetID > 0 {
		for i := range instances {
			if instances[i].TargetID == targetID {
				selectedInstance = &instances[i]
				break
			}
		}
		targetResults, err := a.store.ListTargetWindowResults(r.Context(), targetID, since, 1000)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		points = buildInstanceProbePoints(targetResults)
	}

	writeJSON(w, http.StatusOK, model.ServiceDashboard{
		WindowSeconds:    int64(window.Seconds()),
		GeneratedAt:      now,
		SelectedJob:      selectedJob,
		Services:         services,
		Instances:        instances,
		SelectedInstance: selectedInstance,
		InstancePoints:   points,
	})
}

func (a *API) overviewStats(w http.ResponseWriter, r *http.Request) {
	window, err := parseWindowParam(r.URL.Query().Get("window"), 15*time.Minute)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	now := time.Now()
	targets, err := a.store.ListTargets(r.Context(), false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	results, err := a.store.ListWindowResults(r.Context(), now.Add(-window))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	alerts, err := a.store.ListAlerts(r.Context(), model.AlertFilter{Since: now.Add(-window), Limit: 1000})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	activeTotal, _ := a.activeRuntimeCounts()
	stats := buildOverviewStats(targets, results, alerts, window, activeTotal)
	writeJSON(w, http.StatusOK, stats)
}

func (a *API) jobStats(w http.ResponseWriter, r *http.Request) {
	window, err := parseWindowParam(r.URL.Query().Get("window"), 15*time.Minute)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	now := time.Now()
	targets, err := a.store.ListTargets(r.Context(), false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	results, err := a.store.ListWindowResults(r.Context(), now.Add(-window))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	alerts, err := a.store.ListAlerts(r.Context(), model.AlertFilter{Since: now.Add(-window), Limit: 1000})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	_, activeByJob := a.activeRuntimeCounts()
	writeJSON(w, http.StatusOK, buildJobStats(targets, results, alerts, activeByJob))
}

func (a *API) targetSeries(w http.ResponseWriter, r *http.Request) {
	id, err := parseTargetIDValue(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	window, err := parseWindowParam(r.URL.Query().Get("window"), 15*time.Minute)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	step, err := parseDurationParam(r.URL.Query().Get("step"), 10*time.Second)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if step < time.Second {
		step = time.Second
	}
	if step > window {
		step = window
	}
	results, err := a.store.ListTargetWindowResults(r.Context(), id, time.Now().Add(-window), 1000)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, buildTargetSeries(id, window, step, results))
}

func (a *API) eventsStream(w http.ResponseWriter, r *http.Request) {
	if a.stream == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("event stream is not configured"))
		return
	}
	a.stream.ServeHTTP(w, r)
}

func (a *API) runtimeTargetsSnapshot(w http.ResponseWriter, r *http.Request) {
	if a.runtimeTargets == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("runtime targets snapshot is not configured"))
		return
	}
	value := a.runtimeTargets()
	job := strings.TrimSpace(r.URL.Query().Get("job"))
	limit := parseOptionalLimit(r.URL.Query().Get("limit"))
	if job != "" || r.URL.Query().Get("limit") != "" {
		value = filterRuntimeTargets(value, job, limit)
	}
	writeJSON(w, http.StatusOK, value)
}

func (a *API) runtimeJobsSnapshot(w http.ResponseWriter, r *http.Request) {
	if a.runtimeJobs == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("runtime jobs snapshot is not configured"))
		return
	}
	writeJSON(w, http.StatusOK, a.runtimeJobs())
}

func (a *API) metrics(w http.ResponseWriter, r *http.Request) {
	if a.metricsSnapshot == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("metrics snapshot is not configured"))
		return
	}
	writeJSON(w, http.StatusOK, a.metricsSnapshot())
}

func (a *API) systemStatus(w http.ResponseWriter, r *http.Request) {
	state, err := a.store.GetSystemState(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, a.systemStatusResponse(state))
}

func (a *API) systemStart(w http.ResponseWriter, r *http.Request) {
	a.setSystemRunning(w, r, true)
}

func (a *API) systemStop(w http.ResponseWriter, r *http.Request) {
	a.setSystemRunning(w, r, false)
}

func (a *API) setSystemRunning(w http.ResponseWriter, r *http.Request, running bool) {
	state, err := a.store.SetSystemRunning(r.Context(), running)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if a.systemRuntime != nil {
		if err := a.systemRuntime(r.Context(), running); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
	}
	payload := a.systemStatusResponse(state)
	a.publishStream("system.changed", payload)
	writeJSON(w, http.StatusOK, payload)
}

func (a *API) systemStatusResponse(state model.SystemState) map[string]any {
	activeTotal, _ := a.activeRuntimeCounts()
	return map[string]any{
		"running":        state.Running,
		"updated_at":     state.UpdatedAt,
		"active_targets": activeTotal,
	}
}

func (a *API) publish(eventType string, targetID int64) {
	if a.events == nil {
		return
	}
	a.events.PublishTargetEvent(eventType, targetID)
}

func (a *API) publishStream(eventType string, payload any) {
	if a.stream == nil {
		return
	}
	a.stream.Publish(eventType, payload)
}

func normalizeCreateRequest(req createTargetRequest) (model.Target, error) {
	job, err := normalizeJob(req.Job)
	if err != nil {
		return model.Target{}, err
	}
	name := strings.TrimSpace(req.Name)
	rawURL := strings.TrimSpace(req.URL)
	if name == "" {
		return model.Target{}, fmt.Errorf("name is required")
	}
	if rawURL == "" {
		return model.Target{}, fmt.Errorf("url is required")
	}
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return model.Target{}, fmt.Errorf("url must be a valid http or https URL")
	}

	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	if method != http.MethodGet && method != http.MethodHead {
		return model.Target{}, fmt.Errorf("method must be GET or HEAD")
	}

	if req.TimeoutMS <= 0 {
		req.TimeoutMS = 2000
	}
	if req.IntervalSec <= 0 {
		req.IntervalSec = 10
	}
	if req.TimeoutMS < minTargetTimeoutMS || req.TimeoutMS > maxTargetTimeoutMS {
		return model.Target{}, fmt.Errorf("timeout_ms must be between %d and %d", minTargetTimeoutMS, maxTargetTimeoutMS)
	}
	if req.IntervalSec < minTargetInterval || req.IntervalSec > maxTargetInterval {
		return model.Target{}, fmt.Errorf("interval_sec must be between %d and %d", minTargetInterval, maxTargetInterval)
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	return model.Target{
		Job:         job,
		Name:        name,
		URL:         rawURL,
		Method:      method,
		TimeoutMS:   req.TimeoutMS,
		IntervalSec: req.IntervalSec,
		Enabled:     enabled,
	}, nil
}

func applyUpdateRequest(current model.Target, req updateTargetRequest) (model.Target, error) {
	if req.Job != nil {
		job, err := normalizeJob(*req.Job)
		if err != nil {
			return model.Target{}, err
		}
		current.Job = job
	}
	if req.Name != nil {
		current.Name = strings.TrimSpace(*req.Name)
	}
	if req.URL != nil {
		current.URL = strings.TrimSpace(*req.URL)
	}
	if req.Method != nil {
		current.Method = strings.ToUpper(strings.TrimSpace(*req.Method))
	}
	if req.TimeoutMS != nil {
		current.TimeoutMS = *req.TimeoutMS
	}
	if req.IntervalSec != nil {
		current.IntervalSec = *req.IntervalSec
	}
	if req.Enabled != nil {
		current.Enabled = *req.Enabled
	}
	return validateTarget(current)
}

func validateTarget(target model.Target) (model.Target, error) {
	job, err := normalizeJob(target.Job)
	if err != nil {
		return model.Target{}, err
	}
	target.Job = job
	target.Name = strings.TrimSpace(target.Name)
	target.URL = strings.TrimSpace(target.URL)
	if target.Name == "" {
		return model.Target{}, fmt.Errorf("name is required")
	}
	if target.URL == "" {
		return model.Target{}, fmt.Errorf("url is required")
	}
	parsed, err := url.ParseRequestURI(target.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return model.Target{}, fmt.Errorf("url must be a valid http or https URL")
	}
	target.Method = strings.ToUpper(strings.TrimSpace(target.Method))
	if target.Method == "" {
		target.Method = http.MethodGet
	}
	if target.Method != http.MethodGet && target.Method != http.MethodHead {
		return model.Target{}, fmt.Errorf("method must be GET or HEAD")
	}
	if target.TimeoutMS <= 0 {
		target.TimeoutMS = 2000
	}
	if target.IntervalSec <= 0 {
		target.IntervalSec = 10
	}
	if target.TimeoutMS < minTargetTimeoutMS || target.TimeoutMS > maxTargetTimeoutMS {
		return model.Target{}, fmt.Errorf("timeout_ms must be between %d and %d", minTargetTimeoutMS, maxTargetTimeoutMS)
	}
	if target.IntervalSec < minTargetInterval || target.IntervalSec > maxTargetInterval {
		return model.Target{}, fmt.Errorf("interval_sec must be between %d and %d", minTargetInterval, maxTargetInterval)
	}
	return target, nil
}

func normalizeJob(raw string) (string, error) {
	job := strings.TrimSpace(raw)
	if job == "" {
		return "default", nil
	}
	if len(job) > 64 {
		return "", fmt.Errorf("job must be at most 64 characters")
	}
	for _, r := range job {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			continue
		}
		return "", fmt.Errorf("job may only contain letters, digits, '.', '_', or '-'")
	}
	return job, nil
}

func parseTargetIDValue(r *http.Request) (int64, error) {
	raw := strings.TrimSpace(r.PathValue("id"))
	if raw == "" {
		return parseTargetIDFromPath(r.URL.Path)
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid target id")
	}
	return id, nil
}

func parseTargetIDFromPath(path string) (int64, error) {
	const prefix = "/api/targets/"
	if !strings.HasPrefix(path, prefix) {
		return 0, fmt.Errorf("path must be /api/targets/{id}")
	}
	raw := strings.TrimPrefix(path, prefix)
	raw = strings.TrimSuffix(raw, "/enabled")
	raw = strings.Trim(raw, "/")
	if strings.Contains(raw, "/") {
		return 0, fmt.Errorf("invalid target id")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid target id")
	}
	return id, nil
}

func parseJobValue(r *http.Request) (string, error) {
	raw, err := url.PathUnescape(strings.TrimSpace(r.PathValue("job")))
	if err != nil {
		return "", fmt.Errorf("invalid job")
	}
	return normalizeJob(raw)
}

func eventForEnabled(enabled bool) string {
	if enabled {
		return EventEnabled
	}
	return EventDisabled
}

func parseAlertFilter(r *http.Request) (model.AlertFilter, error) {
	q := r.URL.Query()
	since, err := parseSinceParam(q.Get("since"), 15*time.Minute)
	if err != nil {
		return model.AlertFilter{}, err
	}
	return model.AlertFilter{
		Since: since,
		Job:   strings.TrimSpace(q.Get("job")),
		Level: strings.TrimSpace(q.Get("level")),
		Rule:  strings.TrimSpace(q.Get("rule")),
		Limit: parseLimit(q.Get("limit")),
	}, nil
}

func parseAlertEventFilter(r *http.Request) (model.AlertEventFilter, error) {
	q := r.URL.Query()
	since, err := parseSinceParam(q.Get("since"), 15*time.Minute)
	if err != nil {
		return model.AlertEventFilter{}, err
	}
	return model.AlertEventFilter{
		Since: since,
		Scope: strings.TrimSpace(q.Get("scope")),
		Level: strings.TrimSpace(q.Get("level")),
		Rule:  strings.TrimSpace(q.Get("rule")),
		Limit: parseLimit(q.Get("limit")),
	}, nil
}

func parseSinceParam(raw string, fallback time.Duration) (time.Time, error) {
	d, err := parseWindowParam(raw, fallback)
	if err != nil {
		return time.Time{}, err
	}
	return time.Now().Add(-d), nil
}

func parseDurationParam(raw string, fallback time.Duration) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err == nil && d > 0 {
		return d, nil
	}
	seconds, convErr := strconv.Atoi(raw)
	if convErr == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second, nil
	}
	return 0, fmt.Errorf("invalid duration %q", raw)
}

func parseWindowParam(raw string, fallback time.Duration) (time.Duration, error) {
	d, err := parseDurationParam(raw, fallback)
	if err != nil {
		return 0, err
	}
	if d > maxQueryWindow {
		return 0, fmt.Errorf("duration must be at most %s", maxQueryWindow)
	}
	return d, nil
}

func parseLimit(raw string) int {
	limit, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 100
	}
	if limit <= 0 {
		return 100
	}
	if limit > 1000 {
		return 1000
	}
	return limit
}

func parseOptionalLimit(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit <= 0 {
		return 0
	}
	if limit > 1000 {
		return 1000
	}
	return limit
}

func filterRuntimeTargets(value any, job string, limit int) any {
	data, err := json.Marshal(value)
	if err != nil {
		return value
	}
	var rows []map[string]any
	if err := json.Unmarshal(data, &rows); err != nil {
		return value
	}
	filtered := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		if job != "" && strings.TrimSpace(fmt.Sprint(row["target_job"])) != job {
			continue
		}
		filtered = append(filtered, row)
		if limit > 0 && len(filtered) >= limit {
			break
		}
	}
	return filtered
}

func buildOverviewStats(targets []model.Target, results []model.ProbeResult, alerts []model.Alert, window time.Duration, activeTargets int) model.OverviewStats {
	jobs := make(map[string]struct{})
	stats := resultStats{}
	for _, target := range targets {
		jobs[target.Job] = struct{}{}
		if target.Enabled {
			stats.enabledTargets++
		}
	}
	for _, result := range results {
		stats.addResult(result)
	}
	overview := model.OverviewStats{
		WindowSeconds:    int64(window.Seconds()),
		TotalTargets:     len(targets),
		EnabledTargets:   stats.enabledTargets,
		ActiveTargets:    activeTargets,
		ServiceCount:     len(jobs),
		TotalResults:     stats.total,
		SuccessCount:     stats.success,
		FailureCount:     stats.failure,
		AverageLatencyMS: stats.averageLatency(),
		P95LatencyMS:     percentile(stats.latencies, 95),
		P99LatencyMS:     percentile(stats.latencies, 99),
		ActiveAlertCount: len(alerts),
	}
	overview.SuccessRate = rate(stats.success, stats.total)
	overview.FailureRate = rate(stats.failure, stats.total)
	for _, alert := range alerts {
		if alert.Level == "incident" {
			overview.ActiveIncidentCount++
		}
	}
	return overview
}

func buildJobStats(targets []model.Target, results []model.ProbeResult, alerts []model.Alert, activeByJob map[string]int) []model.JobStats {
	byJob := make(map[string]*jobAccumulator)
	for _, target := range targets {
		job := normalizeJobOrDefault(target.Job)
		acc := ensureJobAccumulator(byJob, job)
		acc.stat.TotalTargets++
		if target.Enabled {
			acc.stat.EnabledTargets++
		}
	}
	for _, result := range results {
		job := normalizeJobOrDefault(result.TargetJob)
		acc := ensureJobAccumulator(byJob, job)
		acc.addResult(result)
	}
	for _, alert := range alerts {
		job := normalizeJobOrDefault(alert.TargetJob)
		acc := ensureJobAccumulator(byJob, job)
		acc.stat.AlertCount++
	}
	out := make([]model.JobStats, 0, len(byJob))
	for job, acc := range byJob {
		acc.stat.ActiveTargets = activeByJob[job]
		acc.stat.SuccessRate = rate(acc.success, acc.total)
		acc.stat.AverageLatencyMS = acc.averageLatency()
		acc.stat.P95LatencyMS = percentile(acc.latencies, 95)
		acc.stat.P99LatencyMS = percentile(acc.latencies, 99)
		out = append(out, acc.stat)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Job < out[j].Job })
	return out
}

func buildServiceSummaries(targets []model.Target, results []model.ProbeResult, alerts []model.Alert, activeByJob map[string]int) []model.ServiceSummary {
	byJob := make(map[string]*serviceAccumulator)
	for _, target := range targets {
		job := normalizeJobOrDefault(target.Job)
		acc := ensureServiceAccumulator(byJob, job)
		acc.summary.TotalTargets++
		if target.Enabled {
			acc.summary.EnabledTargets++
		}
	}
	for _, result := range results {
		job := normalizeJobOrDefault(result.TargetJob)
		acc := ensureServiceAccumulator(byJob, job)
		acc.addResult(result)
	}
	for _, alert := range alerts {
		job := normalizeJobOrDefault(alert.TargetJob)
		acc := ensureServiceAccumulator(byJob, job)
		acc.summary.AlertCount++
		if alert.Level == "incident" {
			acc.summary.IncidentCount++
		}
	}
	out := make([]model.ServiceSummary, 0, len(byJob))
	for job, acc := range byJob {
		acc.summary.ActiveTargets = activeByJob[job]
		acc.summary.SuccessRate = rate(acc.success, acc.total)
		acc.summary.FailureRate = rate(acc.failure, acc.total)
		acc.summary.AverageLatencyMS = acc.averageLatency()
		acc.summary.P95LatencyMS = percentile(acc.latencies, 95)
		acc.summary.Status = serviceStatus(acc.summary)
		out = append(out, acc.summary)
	}
	return out
}

func sortServicesByRisk(services []model.ServiceSummary) {
	sort.Slice(services, func(i, j int) bool {
		a, b := services[i], services[j]
		if a.IncidentCount != b.IncidentCount {
			return a.IncidentCount > b.IncidentCount
		}
		if a.AlertCount != b.AlertCount {
			return a.AlertCount > b.AlertCount
		}
		if a.FailureRate != b.FailureRate {
			return a.FailureRate > b.FailureRate
		}
		if a.P95LatencyMS != b.P95LatencyMS {
			return a.P95LatencyMS > b.P95LatencyMS
		}
		return a.Job < b.Job
	})
}

func defaultServiceJob(services []model.ServiceSummary) string {
	for _, service := range services {
		if service.Job != "default" && service.ActiveTargets > 0 {
			return service.Job
		}
	}
	for _, service := range services {
		if service.ActiveTargets > 0 {
			return service.Job
		}
	}
	for _, service := range services {
		if service.Job != "default" {
			return service.Job
		}
	}
	return services[0].Job
}

func serviceStatus(summary model.ServiceSummary) string {
	if summary.IncidentCount > 0 {
		return "incident"
	}
	if summary.AlertCount > 0 || summary.FailureRate > 0 {
		return "warning"
	}
	if summary.EnabledTargets == 0 {
		return "disabled"
	}
	if summary.ActiveTargets < summary.EnabledTargets {
		return "partial"
	}
	if summary.TotalResults == 0 {
		return "unknown"
	}
	return "healthy"
}

func dashboardTrendStep(window time.Duration) time.Duration {
	if window <= 15*time.Minute {
		return time.Minute
	}
	step := window / 30
	if step < time.Minute {
		return time.Minute
	}
	return step
}

func buildDashboardTrend(window time.Duration, step time.Duration, results []model.ProbeResult) []model.DashboardTrendPoint {
	stepSeconds := int64(step.Seconds())
	if stepSeconds <= 0 {
		stepSeconds = 60
	}
	buckets := make(map[int64]*seriesAccumulator)
	for _, result := range results {
		bucketAt := result.CheckedAt.Unix() / stepSeconds * stepSeconds
		acc := buckets[bucketAt]
		if acc == nil {
			acc = &seriesAccumulator{at: time.Unix(bucketAt, 0)}
			buckets[bucketAt] = acc
		}
		acc.addResult(result)
	}
	keys := make([]int64, 0, len(buckets))
	for key := range buckets {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	points := make([]model.DashboardTrendPoint, 0, len(keys))
	for _, key := range keys {
		acc := buckets[key]
		points = append(points, model.DashboardTrendPoint{
			Time:             acc.at,
			TotalResults:     acc.total,
			SuccessCount:     acc.success,
			FailureCount:     acc.failure,
			SuccessRate:      rate(acc.success, acc.total),
			AverageLatencyMS: acc.averageLatency(),
			P95LatencyMS:     percentile(acc.latencies, 95),
		})
	}
	return points
}

func filterTargetsByJob(targets []model.Target, job string) []model.Target {
	out := make([]model.Target, 0)
	for _, target := range targets {
		if job != "" && normalizeJobOrDefault(target.Job) != job {
			continue
		}
		out = append(out, target)
	}
	return out
}

type instanceWindowAccumulator struct {
	total               int
	success             int
	failure             int
	consecutiveFailures int
}

func (a *instanceWindowAccumulator) add(result model.ProbeResult) {
	a.total++
	if result.Success {
		a.success++
		a.consecutiveFailures = 0
		return
	}
	a.failure++
	a.consecutiveFailures++
}

func buildInstanceSummaries(targets []model.Target, runtimes []runtimeTargetSnapshot, results []model.ProbeResult) []model.InstanceSummary {
	runtimeByID := make(map[int64]runtimeTargetSnapshot, len(runtimes))
	for _, rt := range runtimes {
		runtimeByID[rt.TargetID] = rt
	}
	windowByID := make(map[int64]*instanceWindowAccumulator)
	for _, result := range results {
		acc := windowByID[result.TargetID]
		if acc == nil {
			acc = &instanceWindowAccumulator{}
			windowByID[result.TargetID] = acc
		}
		acc.add(result)
	}
	out := make([]model.InstanceSummary, 0, len(targets))
	for _, target := range targets {
		rt, ok := runtimeByID[target.ID]
		window := windowByID[target.ID]
		row := model.InstanceSummary{
			TargetID:    target.ID,
			TargetJob:   normalizeJobOrDefault(target.Job),
			TargetName:  target.Name,
			URL:         target.URL,
			Method:      target.Method,
			TimeoutMS:   target.TimeoutMS,
			IntervalSec: target.IntervalSec,
			Enabled:     target.Enabled,
			Status:      "disabled",
		}
		if target.Enabled {
			row.Status = "pending"
		}
		if window != nil {
			row.WindowResults = window.total
			row.WindowSuccessCount = window.success
			row.WindowFailureCount = window.failure
			row.WindowSuccessRate = rate(window.success, window.total)
			row.ConsecutiveFailures = window.consecutiveFailures
		}
		if ok {
			row.StartedAt = rt.StartedAt
			row.LastProbeAt = rt.LastProbeAt
			row.LastSuccess = rt.LastSuccess
			row.LastStatus = rt.LastStatus
			row.LastLatency = rt.LastLatency
			row.LastError = rt.LastError
			row.ProbeCount = rt.ProbeCount
			row.SuccessCount = rt.SuccessCount
			row.FailureCount = rt.FailureCount
		}
		row.Status = instanceWindowStatus(row)
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Status != out[j].Status {
			return instanceStatusRank(out[i].Status) < instanceStatusRank(out[j].Status)
		}
		return out[i].TargetName < out[j].TargetName
	})
	return out
}

func instanceStatusRank(status string) int {
	switch status {
	case "failing":
		return 0
	case "warning":
		return 1
	case "pending":
		return 2
	case "partial", "unknown":
		return 3
	case "healthy":
		return 4
	case "disabled":
		return 5
	default:
		return 6
	}
}

func instanceWindowStatus(row model.InstanceSummary) string {
	if !row.Enabled {
		return "disabled"
	}
	if row.WindowResults == 0 {
		return "pending"
	}
	if row.ConsecutiveFailures >= 3 || row.WindowSuccessRate < 50 {
		return "failing"
	}
	if row.ConsecutiveFailures >= 2 || row.WindowSuccessRate < 80 {
		return "warning"
	}
	return "healthy"
}

func buildInstanceProbePoints(results []model.ProbeResult) []model.InstanceProbePoint {
	points := make([]model.InstanceProbePoint, 0, len(results))
	for _, result := range results {
		points = append(points, model.InstanceProbePoint{
			CheckedAt:  result.CheckedAt,
			Success:    result.Success,
			StatusCode: result.StatusCode,
			LatencyMS:  result.LatencyMS,
			ErrorMsg:   result.ErrorMsg,
		})
	}
	return points
}

func buildTargetSeries(targetID int64, window time.Duration, step time.Duration, results []model.ProbeResult) model.TargetSeries {
	stepSeconds := int64(step.Seconds())
	if stepSeconds <= 0 {
		stepSeconds = 1
	}
	buckets := make(map[int64]*seriesAccumulator)
	for _, result := range results {
		if result.TargetID != targetID {
			continue
		}
		bucketAt := result.CheckedAt.Unix() / stepSeconds * stepSeconds
		acc := buckets[bucketAt]
		if acc == nil {
			acc = &seriesAccumulator{at: time.Unix(bucketAt, 0)}
			buckets[bucketAt] = acc
		}
		acc.addResult(result)
	}
	keys := make([]int64, 0, len(buckets))
	for key := range buckets {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	points := make([]model.TargetSeriesPoint, 0, len(keys))
	for _, key := range keys {
		acc := buckets[key]
		points = append(points, model.TargetSeriesPoint{
			Time:             acc.at,
			TotalResults:     acc.total,
			SuccessCount:     acc.success,
			FailureCount:     acc.failure,
			SuccessRate:      rate(acc.success, acc.total),
			AverageLatencyMS: acc.averageLatency(),
			P95LatencyMS:     percentile(acc.latencies, 95),
		})
	}
	return model.TargetSeries{
		TargetID:      targetID,
		WindowSeconds: int64(window.Seconds()),
		StepSeconds:   stepSeconds,
		Points:        points,
	}
}

type resultStats struct {
	enabledTargets int
	total          int
	success        int
	failure        int
	latencyTotal   int64
	latencies      []int64
}

func (s *resultStats) addResult(result model.ProbeResult) {
	s.total++
	if result.Success {
		s.success++
	} else {
		s.failure++
	}
	s.latencyTotal += result.LatencyMS
	s.latencies = append(s.latencies, result.LatencyMS)
}

func (s resultStats) averageLatency() float64 {
	if s.total == 0 {
		return 0
	}
	return float64(s.latencyTotal) / float64(s.total)
}

type jobAccumulator struct {
	stat model.JobStats
	resultStats
}

type serviceAccumulator struct {
	summary model.ServiceSummary
	resultStats
}

func ensureJobAccumulator(byJob map[string]*jobAccumulator, job string) *jobAccumulator {
	acc := byJob[job]
	if acc == nil {
		acc = &jobAccumulator{stat: model.JobStats{Job: job}}
		byJob[job] = acc
	}
	return acc
}

func ensureServiceAccumulator(byJob map[string]*serviceAccumulator, job string) *serviceAccumulator {
	acc := byJob[job]
	if acc == nil {
		acc = &serviceAccumulator{summary: model.ServiceSummary{Job: job}}
		byJob[job] = acc
	}
	return acc
}

type seriesAccumulator struct {
	at time.Time
	resultStats
}

func rate(count int, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(count) * 100 / float64(total)
}

func percentile(values []int64, pct int) int64 {
	if len(values) == 0 {
		return 0
	}
	cp := append([]int64(nil), values...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	idx := (len(cp)*pct + 99) / 100
	if idx <= 0 {
		idx = 1
	}
	if idx > len(cp) {
		idx = len(cp)
	}
	return cp[idx-1]
}

func normalizeJobOrDefault(job string) string {
	job = strings.TrimSpace(job)
	if job == "" {
		return "default"
	}
	return job
}

func (a *API) activeRuntimeCounts() (int, map[string]int) {
	counts := make(map[string]int)
	if a.runtimeTargets == nil {
		return 0, counts
	}
	data, err := json.Marshal(a.runtimeTargets())
	if err != nil {
		return 0, counts
	}
	var targets []struct {
		TargetJob string `json:"target_job"`
	}
	if err := json.Unmarshal(data, &targets); err != nil {
		return 0, counts
	}
	for _, target := range targets {
		counts[normalizeJobOrDefault(target.TargetJob)]++
	}
	return len(targets), counts
}

type runtimeTargetSnapshot struct {
	TargetID     int64     `json:"target_id"`
	TargetJob    string    `json:"target_job"`
	TargetName   string    `json:"target_name"`
	URL          string    `json:"url"`
	Method       string    `json:"method"`
	TimeoutMS    int       `json:"timeout_ms"`
	IntervalSec  int       `json:"interval_sec"`
	StartedAt    time.Time `json:"started_at"`
	LastProbeAt  time.Time `json:"last_probe_at"`
	LastSuccess  bool      `json:"last_success"`
	LastStatus   int       `json:"last_status"`
	LastLatency  int64     `json:"last_latency_ms"`
	LastError    string    `json:"last_error"`
	ProbeCount   uint64    `json:"probe_count"`
	SuccessCount uint64    `json:"success_count"`
	FailureCount uint64    `json:"failure_count"`
}

func (a *API) runtimeTargetSnapshots() []runtimeTargetSnapshot {
	if a.runtimeTargets == nil {
		return nil
	}
	data, err := json.Marshal(a.runtimeTargets())
	if err != nil {
		return nil
	}
	var targets []runtimeTargetSnapshot
	if err := json.Unmarshal(data, &targets); err != nil {
		return nil
	}
	return targets
}

func (a *API) resultQueueSnapshot() (int, int) {
	if a.metricsSnapshot == nil {
		return 0, 0
	}
	data, err := json.Marshal(a.metricsSnapshot())
	if err != nil {
		return 0, 0
	}
	var snapshot struct {
		ResultQueueLen      int `json:"result_queue_len"`
		ResultQueueCapacity int `json:"result_queue_capacity"`
	}
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return 0, 0
	}
	return snapshot.ResultQueueLen, snapshot.ResultQueueCapacity
}

func parseOptionalID(raw string) int64 {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
