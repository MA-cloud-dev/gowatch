package evaluation

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestIntegrationEvaluationScenarioPersistence(t *testing.T) {
	dsn := os.Getenv("GOWATCH_TEST_DSN")
	if dsn == "" {
		t.Skip("set GOWATCH_TEST_DSN to run MySQL integration test")
	}

	repo, err := Open(dsn, 5, 2, time.Minute)
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()
	if err := repo.InitEvaluationSchema(ctx); err != nil {
		t.Fatalf("init evaluation schema: %v", err)
	}

	batchID := "integration-" + time.Now().Format("20060102150405")
	scenarioID, err := repo.UpsertScenario(ctx, ScenarioDefinition{
		BatchID:             batchID,
		Name:                EndpointBorderlineSlow,
		Description:         "integration negative sample",
		ExpectedSuccessRate: 100,
		LatencyMinMS:        820,
		LatencyMaxMS:        1100,
		NegativeSample:      true,
	})
	if err != nil {
		t.Fatalf("upsert scenario: %v", err)
	}

	targetID := time.Now().UnixNano()
	if err := repo.SaveTargetScenario(ctx, targetID, scenarioID, batchID, "http://localhost:9000"); err != nil {
		t.Fatalf("save target scenario: %v", err)
	}

	mappings, resolvedBatchID, err := repo.loadTargetScenarios(ctx, batchID)
	if err != nil {
		t.Fatalf("load target scenarios: %v", err)
	}
	if resolvedBatchID != batchID {
		t.Fatalf("resolvedBatchID=%q, want %q", resolvedBatchID, batchID)
	}
	got, ok := mappings[targetID]
	if !ok {
		t.Fatalf("missing target scenario mapping for %d", targetID)
	}
	if got.Name != EndpointBorderlineSlow || !got.NegativeSample {
		t.Fatalf("mapping=%#v", got)
	}
}
