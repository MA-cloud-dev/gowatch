package storage

import (
	"context"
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

	target, err := store.CreateTarget(ctx, model.Target{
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

	result := model.ProbeResult{
		TargetID:   target.ID,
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
			TargetName: target.Name,
			URL:        target.URL,
			Success:    true,
			StatusCode: 200,
			LatencyMS:  13,
			CheckedAt:  time.Now(),
		},
		{
			TargetID:   target.ID,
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
		EventKey:      "integration-event",
		RuleName:      "failure_rate",
		Level:         "incident",
		Scope:         "integration",
		AffectedCount: 3,
		SampleTargets: "integration-target",
		Message:       "integration event",
		FirstSeenAt:   time.Now(),
		LastSeenAt:    time.Now(),
		CreatedAt:     time.Now(),
	}); err != nil {
		t.Fatalf("upsert alert event: %v", err)
	}

	rows, err := store.ListWindowResults(ctx, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatalf("list window results: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("expected at least one window result")
	}
}
