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

type fakePublisher struct {
	events []publishedEvent
}

type publishedEvent struct {
	eventType string
	payload   any
}

func (f *fakePublisher) Publish(eventType string, payload any) {
	f.events = append(f.events, publishedEvent{eventType: eventType, payload: payload})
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

func TestAggregatorUsesTargetJobAsScope(t *testing.T) {
	store := &fakeEventStore{}
	agg := NewAggregator(store, time.Minute, 2, nil)
	now := time.Unix(1000, 0)

	for i := 1; i <= 2; i++ {
		alert := alertFor(i, "mock-random-500-"+itoa(i), rule.RuleFailureRate, "warning", now)
		alert.TargetJob = "payment"
		if err := agg.Send(context.Background(), alert); err != nil {
			t.Fatalf("send: %v", err)
		}
	}

	if len(store.events) != 1 {
		t.Fatalf("events=%d, want 1", len(store.events))
	}
	if got := store.events[0].Scope; got != "payment" {
		t.Fatalf("scope=%q, want payment", got)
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

func TestAggregatorPublishesDetailAndAggregateEvents(t *testing.T) {
	store := &fakeEventStore{}
	publisher := &fakePublisher{}
	agg := NewAggregator(store, time.Minute, 2, nil).WithEventPublisher(publisher)
	now := time.Unix(1000, 0)

	for i := 1; i <= 2; i++ {
		if err := agg.Send(context.Background(), alertFor(i, "mock-random-500-"+itoa(i), rule.RuleFailureRate, "warning", now)); err != nil {
			t.Fatalf("send: %v", err)
		}
	}

	if len(publisher.events) != 3 {
		t.Fatalf("published events=%d, want 3", len(publisher.events))
	}
	if publisher.events[0].eventType != "alert.detail" || publisher.events[1].eventType != "alert.detail" || publisher.events[2].eventType != "alert.aggregate" {
		t.Fatalf("events=%#v", publisher.events)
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
