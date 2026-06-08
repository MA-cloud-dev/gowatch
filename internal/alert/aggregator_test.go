package alert

import (
	"context"
	"strconv"
	"testing"
	"time"

	"gowatch/internal/model"
	"gowatch/internal/rule"
)

type fakeEventStore struct {
	alerts []model.Alert
	events []model.AlertEvent
}

func (f *fakeEventStore) InsertAlert(ctx context.Context, alert model.Alert) error {
	f.alerts = append(f.alerts, alert)
	return nil
}

func (f *fakeEventStore) UpsertAlertEvent(ctx context.Context, event model.AlertEvent) error {
	f.events = append(f.events, event)
	return nil
}

func TestAggregatorDoesNotAggregateBelowThreshold(t *testing.T) {
	store := &fakeEventStore{}
	agg := NewAggregator(store, time.Minute, 3, nil)
	now := time.Unix(1000, 0)

	for i := 1; i <= 2; i++ {
		if err := agg.Send(context.Background(), alertFor(i, "mock-random-500-"+itoa(i), rule.RuleFailureRate, "warning", now)); err != nil {
			t.Fatalf("send: %v", err)
		}
	}

	if len(store.alerts) != 2 {
		t.Fatalf("alerts=%d, want 2", len(store.alerts))
	}
	if len(store.events) != 0 {
		t.Fatalf("events=%d, want 0", len(store.events))
	}
}

func TestAggregatorCreatesEventAtThreshold(t *testing.T) {
	store := &fakeEventStore{}
	agg := NewAggregator(store, time.Minute, 3, nil)
	now := time.Unix(1000, 0)

	for i := 1; i <= 3; i++ {
		if err := agg.Send(context.Background(), alertFor(i, "mock-random-500-"+itoa(i), rule.RuleFailureRate, "warning", now)); err != nil {
			t.Fatalf("send: %v", err)
		}
	}

	if len(store.events) != 1 {
		t.Fatalf("events=%d, want 1", len(store.events))
	}
	event := store.events[0]
	if event.AffectedCount != 3 || event.Scope != "random-500" || event.Level != "incident" {
		t.Fatalf("event=%#v", event)
	}
}

func TestAggregatorAlertStormIsIncident(t *testing.T) {
	store := &fakeEventStore{}
	agg := NewAggregator(store, time.Minute, 3, nil)
	now := time.Unix(1000, 0)

	for i := 1; i <= 3; i++ {
		if err := agg.Send(context.Background(), alertFor(i, "mock-alert-storm-"+itoa(i), rule.RuleFailureRate, "warning", now)); err != nil {
			t.Fatalf("send: %v", err)
		}
	}

	if got := store.events[0].Level; got != "incident" {
		t.Fatalf("level=%q, want incident", got)
	}
}

func TestAggregatorDowngradesNegativeSampleDetail(t *testing.T) {
	store := &fakeEventStore{}
	agg := NewAggregator(store, time.Minute, 3, nil)
	now := time.Unix(1000, 0)

	if err := agg.Send(context.Background(), alertFor(1, "mock-minor-flaky-1", rule.RuleFailureRate, "warning", now)); err != nil {
		t.Fatalf("send: %v", err)
	}

	if got := store.alerts[0].Level; got != "info" {
		t.Fatalf("detail level=%q, want info", got)
	}
}

func alertFor(targetID int, targetName string, ruleName string, level string, at time.Time) model.Alert {
	return model.Alert{
		TargetID:   int64(targetID),
		TargetName: targetName,
		RuleName:   ruleName,
		Level:      level,
		Message:    "test",
		CreatedAt:  at,
	}
}

func itoa(v int) string {
	return strconv.Itoa(v)
}
