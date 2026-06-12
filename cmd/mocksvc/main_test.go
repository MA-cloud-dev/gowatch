package main

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"gowatch/internal/rule"
)

func TestEnterpriseInstanceSpecsGroupByJob(t *testing.T) {
	instances := enterpriseInstanceSpecs(5)
	if len(instances) == 0 {
		t.Fatal("expected enterprise instances")
	}

	jobs := map[string]int{}
	profiles := map[string]bool{}
	for _, inst := range instances {
		jobs[inst.Job]++
		profiles[inst.Scenario.Name] = true
		if inst.Scenario.IntervalSec <= 0 {
			t.Fatalf("instance %s/%s has invalid interval", inst.Job, inst.Instance)
		}
		if inst.Scenario.TimeoutMS <= 0 {
			t.Fatalf("instance %s/%s has invalid timeout", inst.Job, inst.Instance)
		}
	}

	for _, job := range []string{"payment", "mysql", "order", "inventory", "user"} {
		if jobs[job] < 2 {
			t.Fatalf("job %s instances=%d, want at least 2", job, jobs[job])
		}
	}
	for _, profile := range []string{"ok", "slow", "timeout", "always-500", "random-500"} {
		if !profiles[profile] {
			t.Fatalf("missing profile %s", profile)
		}
	}
}

func TestSeedCountForProfile(t *testing.T) {
	tests := []struct {
		profile string
		want    int
	}{
		{profile: "", want: 500},
		{profile: "standard", want: 500},
		{profile: "demo", want: 100},
		{profile: "stress", want: 3000},
	}
	for _, tt := range tests {
		got, err := seedCountForProfile(tt.profile)
		if err != nil {
			t.Fatalf("seedCountForProfile(%q): %v", tt.profile, err)
		}
		if got != tt.want {
			t.Fatalf("seedCountForProfile(%q)=%d, want %d", tt.profile, got, tt.want)
		}
	}
	if _, err := seedCountForProfile("unknown"); err == nil {
		t.Fatal("expected unknown profile to fail")
	}
}

func TestBuildEnterpriseURLForTarget(t *testing.T) {
	inst := enterpriseInstanceSpec{
		Job:      "payment",
		Instance: "instance-01",
		Scenario: scenarioSeedSpec{
			Name: "slow",
		},
	}
	got := buildEnterpriseURLForTarget("http://localhost:9000/", inst, "batch-1", time.Unix(1000, 0), 7)
	want := "http://localhost:9000/mock/payment/instance-01/slow?batch=batch-1&start_unix=1000&slot=7"
	if got != want {
		t.Fatalf("url=%q, want %q", got, want)
	}
}

func TestHighLatencyProfilesHaveEnoughTimeoutBudget(t *testing.T) {
	instances := enterpriseInstanceSpecs(5)
	for _, inst := range instances {
		if !strings.Contains(inst.Scenario.ExpectedAlertRules, rule.RuleHighLatency) {
			continue
		}
		if int64(inst.Scenario.TimeoutMS) <= inst.Scenario.LatencyMaxMS {
			t.Fatalf("%s/%s profile=%s timeout_ms=%d must exceed latency max %d",
				inst.Job,
				inst.Instance,
				inst.Scenario.Name,
				inst.Scenario.TimeoutMS,
				inst.Scenario.LatencyMaxMS,
			)
		}
	}
}

func TestMinorFlakyCounterIsScopedByBatchAndPath(t *testing.T) {
	minorFlakyCounts = sync.Map{}
	reqA := httptest.NewRequest("GET", "/mock/order/instance-01/minor-flaky?batch=batch-a&slot=1", nil)
	reqB := httptest.NewRequest("GET", "/mock/order/instance-01/minor-flaky?batch=batch-b&slot=1", nil)
	reqC := httptest.NewRequest("GET", "/mock/inventory/instance-01/minor-flaky?batch=batch-a&slot=1", nil)

	if got := incrementMinorFlaky(reqA); got != 1 {
		t.Fatalf("batch a first count=%d, want 1", got)
	}
	if got := incrementMinorFlaky(reqB); got != 1 {
		t.Fatalf("batch b first count=%d, want 1", got)
	}
	if got := incrementMinorFlaky(reqC); got != 1 {
		t.Fatalf("inventory first count=%d, want 1", got)
	}
	if got := incrementMinorFlaky(reqA); got != 2 {
		t.Fatalf("batch a second count=%d, want 2", got)
	}
}
