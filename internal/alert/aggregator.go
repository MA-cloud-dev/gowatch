package alert

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"gowatch/internal/metrics"
	"gowatch/internal/model"
	"gowatch/internal/rule"
)

type EventStorage interface {
	InsertAlert(ctx context.Context, alert model.Alert) error
	UpsertAlertEvent(ctx context.Context, event model.AlertEvent) error
}

type EventPublisher interface {
	Publish(eventType string, payload any)
}

type Aggregator struct {
	store      EventStorage
	window     time.Duration
	minTargets int
	metrics    *metrics.Counters
	events     EventPublisher

	mu      sync.Mutex
	buckets map[string]*aggregateBucket
}

type aggregateBucket struct {
	eventKey string
	ruleName string
	level    string
	scope    string
	windowAt time.Time
	targets  map[int64]string
	logged   bool
}

func NewAggregator(store EventStorage, window time.Duration, minTargets int, counters *metrics.Counters) *Aggregator {
	if window <= 0 {
		window = time.Minute
	}
	if minTargets <= 0 {
		minTargets = 3
	}
	return &Aggregator{
		store:      store,
		window:     window,
		minTargets: minTargets,
		metrics:    counters,
		buckets:    make(map[string]*aggregateBucket),
	}
}

func (a *Aggregator) WithEventPublisher(events EventPublisher) *Aggregator {
	a.events = events
	return a
}

func (a *Aggregator) Send(ctx context.Context, alert model.Alert) error {
	alert.Level = normalizeDetailLevel(alert)
	if a.store != nil {
		if err := a.store.InsertAlert(ctx, alert); err != nil {
			return err
		}
	}
	a.publish("alert.detail", alert)
	if a.metrics != nil {
		a.metrics.IncAlertDetail()
	}

	bucket := a.addToBucket(alert)
	if len(bucket.targets) < a.minTargets {
		log.Printf("ALERT level=%s target_id=%d target_name=%s rule=%s scope=%s message=%s",
			alert.Level, alert.TargetID, alert.TargetName, alert.RuleName, bucket.scope, alert.Message)
		return nil
	}

	event := bucket.toEvent(a.minTargets)
	newAggregate := !bucket.logged
	if a.store != nil {
		if err := a.store.UpsertAlertEvent(ctx, event); err != nil {
			return err
		}
	}
	a.publish("alert.aggregate", event)
	if newAggregate && a.metrics != nil {
		a.metrics.IncAlertAggregateEvent()
	}
	if newAggregate {
		log.Printf("ALERT_EVENT level=%s scope=%s rule=%s affected=%d samples=%s message=%s",
			event.Level, event.Scope, event.RuleName, event.AffectedCount, event.SampleTargets, event.Message)
		bucket.logged = true
	}
	return nil
}

func (a *Aggregator) publish(eventType string, payload any) {
	if a.events == nil {
		return
	}
	a.events.Publish(eventType, payload)
}

func (a *Aggregator) addToBucket(alert model.Alert) *aggregateBucket {
	scope := inferScope(alert)
	windowAt := alert.CreatedAt.Truncate(a.window)
	if windowAt.IsZero() {
		windowAt = time.Now().Truncate(a.window)
	}
	level := normalizeAggregateLevel(alert, scope)
	key := strings.Join([]string{alert.RuleName, level, scope, strconv.FormatInt(windowAt.Unix(), 10)}, "|")

	a.mu.Lock()
	defer a.mu.Unlock()
	bucket, ok := a.buckets[key]
	if !ok {
		bucket = &aggregateBucket{
			eventKey: key,
			ruleName: alert.RuleName,
			level:    level,
			scope:    scope,
			windowAt: windowAt,
			targets:  make(map[int64]string),
		}
		a.buckets[key] = bucket
	}
	bucket.targets[alert.TargetID] = alert.TargetName
	return bucket
}

func (b *aggregateBucket) toEvent(minTargets int) model.AlertEvent {
	samples := make([]string, 0, 5)
	for id, name := range b.targets {
		samples = append(samples, fmt.Sprintf("%d:%s", id, name))
		if len(samples) >= 5 {
			break
		}
	}
	count := len(b.targets)
	message := fmt.Sprintf("%s %s affected %d targets in scope %s", b.level, b.ruleName, count, b.scope)
	if count >= minTargets {
		message = fmt.Sprintf("aggregated %s %s affected %d targets in scope %s", b.level, b.ruleName, count, b.scope)
	}
	return model.AlertEvent{
		EventKey:      b.eventKey,
		RuleName:      b.ruleName,
		Level:         b.level,
		Scope:         b.scope,
		AffectedCount: count,
		SampleTargets: strings.Join(samples, ", "),
		Message:       message,
		FirstSeenAt:   b.windowAt,
		LastSeenAt:    time.Now(),
		CreatedAt:     time.Now(),
	}
}

func normalizeDetailLevel(a model.Alert) string {
	scope := inferScope(a)
	switch scope {
	case "minor-flaky", "borderline-slow":
		return "info"
	default:
		return a.Level
	}
}

func normalizeAggregateLevel(a model.Alert, scope string) string {
	switch scope {
	case "minor-flaky", "borderline-slow":
		return "info"
	case "alert-storm":
		return "incident"
	}
	if a.RuleName == rule.RuleFailureRate {
		return "incident"
	}
	return a.Level
}

func inferScope(alert model.Alert) string {
	targetJob := strings.TrimSpace(alert.TargetJob)
	if targetJob != "" {
		return targetJob
	}
	targetName := alert.TargetName
	const prefix = "mock-"
	if !strings.HasPrefix(targetName, prefix) {
		return targetName
	}
	raw := strings.TrimPrefix(targetName, prefix)
	idx := strings.LastIndex(raw, "-")
	if idx <= 0 {
		return raw
	}
	if _, err := strconv.Atoi(raw[idx+1:]); err == nil {
		return raw[:idx]
	}
	return raw
}
