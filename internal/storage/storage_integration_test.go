package storage

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"gowatch/internal/model"
)

func TestIntegrationMySQLStorage(t *testing.T) {
	dsn := os.Getenv("GOWATCH_TEST_DSN")
	if dsn == "" {
		t.Skip("set GOWATCH_TEST_DSN to run MySQL integration test")
	}

	store, err := Open(dsn, 5, 2, time.Minute)
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	if err := store.InitSchema(ctx); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	initialState, err := store.GetSystemState(ctx)
	if err != nil {
		t.Fatalf("get initial system state: %v", err)
	}
	if !initialState.Running {
		if _, err := store.SetSystemRunning(ctx, true); err != nil {
			t.Fatalf("restore existing stopped system state: %v", err)
		}
	}
	stoppedState, err := store.SetSystemRunning(ctx, false)
	if err != nil {
		t.Fatalf("set system stopped: %v", err)
	}
	if stoppedState.Running {
		t.Fatal("system state should be stopped")
	}
	readStoppedState, err := store.GetSystemState(ctx)
	if err != nil {
		t.Fatalf("read stopped system state: %v", err)
	}
	if readStoppedState.Running {
		t.Fatal("stored system state should remain stopped")
	}
	if _, err := store.SetSystemRunning(ctx, true); err != nil {
		t.Fatalf("restore system running: %v", err)
	}

	job := fmt.Sprintf("integration-%d", time.Now().UnixNano())
	target, err := store.CreateTarget(ctx, model.Target{
		Job:         job,
		Name:        "integration-target",
		URL:         "http://localhost:9000/ok",
		Method:      "GET",
		TimeoutMS:   1000,
		IntervalSec: 5,
		Enabled:     true,
	})
	if err != nil {
		t.Fatalf("create target: %v", err)
	}
	if target.ID == 0 {
		t.Fatal("created target id is zero")
	}
	if target.Job != job {
		t.Fatalf("created target job=%q, want %s", target.Job, job)
	}

	result := model.ProbeResult{
		TargetID:   target.ID,
		TargetJob:  target.Job,
		TargetName: target.Name,
		URL:        target.URL,
		Success:    true,
		StatusCode: 200,
		LatencyMS:  12,
		CheckedAt:  time.Now(),
	}
	if err := store.InsertProbeResult(ctx, result); err != nil {
		t.Fatalf("insert result: %v", err)
	}
	if err := store.InsertProbeResults(ctx, []model.ProbeResult{
		{
			TargetID:   target.ID,
			TargetJob:  target.Job,
			TargetName: target.Name,
			URL:        target.URL,
			Success:    true,
			StatusCode: 200,
			LatencyMS:  13,
			CheckedAt:  time.Now(),
		},
		{
			TargetID:   target.ID,
			TargetJob:  target.Job,
			TargetName: target.Name,
			URL:        target.URL,
			Success:    false,
			StatusCode: 500,
			LatencyMS:  14,
			CheckedAt:  time.Now(),
		},
	}); err != nil {
		t.Fatalf("insert result batch: %v", err)
	}

	if err := store.UpsertAlertEvent(ctx, model.AlertEvent{
		EventKey:      job + "-event",
		RuleName:      "failure_rate",
		Level:         "incident",
		Scope:         job,
		AffectedCount: 3,
		SampleTargets: "integration-target",
		Message:       "integration event",
		FirstSeenAt:   time.Now(),
		LastSeenAt:    time.Now(),
		CreatedAt:     time.Now(),
	}); err != nil {
		t.Fatalf("upsert alert event: %v", err)
	}
	if err := store.InsertAlert(ctx, model.Alert{
		TargetID:   target.ID,
		TargetJob:  target.Job,
		TargetName: target.Name,
		RuleName:   "failure_rate",
		Level:      "incident",
		Message:    "integration alert",
		CreatedAt:  time.Now(),
	}); err != nil {
		t.Fatalf("insert alert: %v", err)
	}

	rows, err := store.ListWindowResults(ctx, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatalf("list window results: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("expected at least one window result")
	}
	targetRows, err := store.ListTargetWindowResults(ctx, target.ID, time.Now().Add(-time.Minute), 10)
	if err != nil {
		t.Fatalf("list target window results: %v", err)
	}
	if len(targetRows) == 0 {
		t.Fatal("expected at least one target window result")
	}
	serviceRows, err := store.ListServiceWindowResults(ctx, job, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatalf("list service window results: %v", err)
	}
	if len(serviceRows) == 0 {
		t.Fatal("expected at least one service window result")
	}
	alerts, err := store.ListAlerts(ctx, model.AlertFilter{Since: time.Now().Add(-time.Minute), Job: job, Level: "incident", Rule: "failure_rate", Limit: 10})
	if err != nil {
		t.Fatalf("list alerts: %v", err)
	}
	if len(alerts) == 0 {
		t.Fatal("expected at least one alert")
	}
	events, err := store.ListAlertEvents(ctx, model.AlertEventFilter{Since: time.Now().Add(-time.Minute), Scope: job, Level: "incident", Rule: "failure_rate", Limit: 10})
	if err != nil {
		t.Fatalf("list alert events: %v", err)
	}
	if len(events) == 0 {
		t.Fatal("expected at least one alert event")
	}
	ids, err := store.SetJobEnabled(ctx, job, false)
	if err != nil {
		t.Fatalf("set job enabled: %v", err)
	}
	if len(ids) != 1 || ids[0] != target.ID {
		t.Fatalf("set job enabled ids=%#v, want target %d", ids, target.ID)
	}
	ids, err = store.DeleteJob(ctx, job)
	if err != nil {
		t.Fatalf("delete job: %v", err)
	}
	if len(ids) != 1 || ids[0] != target.ID {
		t.Fatalf("delete job ids=%#v, want target %d", ids, target.ID)
	}
}
