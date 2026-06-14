package target

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gowatch/internal/model"
)

type fakeAPIStore struct {
	targets     []model.Target
	results     []model.ProbeResult
	alerts      []model.Alert
	alertEvents []model.AlertEvent
	systemState model.SystemState
}

func (f *fakeAPIStore) CreateTarget(ctx context.Context, target model.Target) (model.Target, error) {
	target.ID = int64(len(f.targets) + 1)
	f.targets = append(f.targets, target)
	return target, nil
}

func (f *fakeAPIStore) ListTargets(ctx context.Context, enabledOnly bool) ([]model.Target, error) {
	out := make([]model.Target, 0, len(f.targets))
	for _, target := range f.targets {
		if enabledOnly && !target.Enabled {
			continue
		}
		out = append(out, target)
	}
	return out, nil
}

func (f *fakeAPIStore) GetTarget(ctx context.Context, id int64) (model.Target, error) {
	for _, target := range f.targets {
		if target.ID == id {
			return target, nil
		}
	}
	return model.Target{}, context.Canceled
}

func (f *fakeAPIStore) UpdateTarget(ctx context.Context, target model.Target) (model.Target, error) {
	for i := range f.targets {
		if f.targets[i].ID == target.ID {
			f.targets[i] = target
			return target, nil
		}
	}
	return model.Target{}, context.Canceled
}

func (f *fakeAPIStore) DeleteTarget(ctx context.Context, id int64) error {
	for i := range f.targets {
		if f.targets[i].ID == id {
			f.targets = append(f.targets[:i], f.targets[i+1:]...)
			return nil
		}
	}
	return context.Canceled
}

func (f *fakeAPIStore) SetTargetEnabled(ctx context.Context, id int64, enabled bool) error {
	for i := range f.targets {
		if f.targets[i].ID == id {
			f.targets[i].Enabled = enabled
			return nil
		}
	}
	return nil
}

func (f *fakeAPIStore) SetJobEnabled(ctx context.Context, job string, enabled bool) ([]int64, error) {
	ids := make([]int64, 0)
	for i := range f.targets {
		if f.targets[i].Job == job {
			f.targets[i].Enabled = enabled
			ids = append(ids, f.targets[i].ID)
		}
	}
	return ids, nil
}

func (f *fakeAPIStore) DeleteJob(ctx context.Context, job string) ([]int64, error) {
	ids := make([]int64, 0)
	kept := make([]model.Target, 0, len(f.targets))
	for _, target := range f.targets {
		if target.Job == job {
			ids = append(ids, target.ID)
			continue
		}
		kept = append(kept, target)
	}
	f.targets = kept
	return ids, nil
}

func (f *fakeAPIStore) GetSystemState(ctx context.Context) (model.SystemState, error) {
	if f.systemState.UpdatedAt.IsZero() {
		f.systemState = model.SystemState{Running: true, UpdatedAt: time.Now()}
	}
	return f.systemState, nil
}

func (f *fakeAPIStore) SetSystemRunning(ctx context.Context, running bool) (model.SystemState, error) {
	f.systemState = model.SystemState{Running: running, UpdatedAt: time.Now()}
	return f.systemState, nil
}

func (f *fakeAPIStore) ListWindowResults(ctx context.Context, since time.Time) ([]model.ProbeResult, error) {
	out := make([]model.ProbeResult, 0, len(f.results))
	for _, result := range f.results {
		if result.CheckedAt.After(since) || result.CheckedAt.Equal(since) {
			out = append(out, result)
		}
	}
	return out, nil
}

func (f *fakeAPIStore) ListTargetWindowResults(ctx context.Context, targetID int64, since time.Time, limit int) ([]model.ProbeResult, error) {
	out := make([]model.ProbeResult, 0, len(f.results))
	for _, result := range f.results {
		if result.TargetID != targetID {
			continue
		}
		if result.CheckedAt.Before(since) {
			continue
		}
		out = append(out, result)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (f *fakeAPIStore) ListServiceWindowResults(ctx context.Context, job string, since time.Time) ([]model.ProbeResult, error) {
	out := make([]model.ProbeResult, 0, len(f.results))
	for _, result := range f.results {
		if result.TargetJob != job {
			continue
		}
		if result.CheckedAt.Before(since) {
			continue
		}
		out = append(out, result)
	}
	return out, nil
}

func (f *fakeAPIStore) ListAlerts(ctx context.Context, filter model.AlertFilter) ([]model.Alert, error) {
	return f.alerts, nil
}

func (f *fakeAPIStore) ListAlertEvents(ctx context.Context, filter model.AlertEventFilter) ([]model.AlertEvent, error) {
	return f.alertEvents, nil
}

type fakePublisher struct {
	events []publishedEvent
}

type publishedEvent struct {
	eventType string
	targetID  int64
}

func (f *fakePublisher) PublishTargetEvent(eventType string, targetID int64) {
	f.events = append(f.events, publishedEvent{eventType: eventType, targetID: targetID})
}

func TestNormalizeCreateRequestDefaultsJob(t *testing.T) {
	got, err := normalizeCreateRequest(createTargetRequest{
		Name: "demo",
		URL:  "http://localhost:9000/ok",
	})
	if err != nil {
		t.Fatalf("normalizeCreateRequest: %v", err)
	}
	if got.Job != "default" {
		t.Fatalf("job=%q, want default", got.Job)
	}
}

func TestNormalizeCreateRequestValidatesJob(t *testing.T) {
	_, err := normalizeCreateRequest(createTargetRequest{
		Job:  "payment service",
		Name: "demo",
		URL:  "http://localhost:9000/ok",
	})
	if err == nil {
		t.Fatal("expected invalid job error")
	}
}

func TestNormalizeCreateRequestTrimsJob(t *testing.T) {
	got, err := normalizeCreateRequest(createTargetRequest{
		Job:  " payment.api_1 ",
		Name: "demo",
		URL:  "http://localhost:9000/ok",
	})
	if err != nil {
		t.Fatalf("normalizeCreateRequest: %v", err)
	}
	if got.Job != "payment.api_1" {
		t.Fatalf("job=%q, want payment.api_1", got.Job)
	}
}

func TestNormalizeCreateRequestRejectsExtremeProbeSettings(t *testing.T) {
	for _, req := range []createTargetRequest{
		{Name: "demo", URL: "http://example.com/ok", TimeoutMS: 1, IntervalSec: 10},
		{Name: "demo", URL: "http://example.com/ok", TimeoutMS: 1000, IntervalSec: maxTargetInterval + 1},
	} {
		if _, err := normalizeCreateRequest(req); err == nil {
			t.Fatalf("expected validation error for request=%#v", req)
		}
	}
}

func TestParseWindowParamRejectsInvalidAndOversizedWindow(t *testing.T) {
	for _, raw := range []string{"0", "-1s", "25h"} {
		if _, err := parseWindowParam(raw, time.Minute); err == nil {
			t.Fatalf("expected duration %q to be rejected", raw)
		}
	}
}

func TestCreateTargetPublishesEvent(t *testing.T) {
	store := &fakeAPIStore{}
	events := &fakePublisher{}
	api := NewAPIWithEvents(store, events)
	body := bytes.NewBufferString(`{"job":"payment","name":"demo","url":"http://localhost:9000/ok","enabled":true}`)
	req := httptest.NewRequest(http.MethodPost, "/api/targets", body)
	rec := httptest.NewRecorder()

	api.createTarget(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(events.events) != 1 {
		t.Fatalf("events=%d, want 1", len(events.events))
	}
	if events.events[0].eventType != EventCreated || events.events[0].targetID != 1 {
		t.Fatalf("event=%#v", events.events[0])
	}
}

func TestSetEnabledPublishesDisabledEvent(t *testing.T) {
	store := &fakeAPIStore{}
	events := &fakePublisher{}
	api := NewAPIWithEvents(store, events)
	body, _ := json.Marshal(setEnabledRequest{Enabled: false})
	req := httptest.NewRequest(http.MethodPatch, "/api/targets/7/enabled", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	api.setEnabled(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(events.events) != 1 {
		t.Fatalf("events=%d, want 1", len(events.events))
	}
	if events.events[0].eventType != EventDisabled || events.events[0].targetID != 7 {
		t.Fatalf("event=%#v", events.events[0])
	}
}

func TestUpdateTargetPublishesUpdatedEvent(t *testing.T) {
	store := &fakeAPIStore{targets: []model.Target{
		{ID: 7, Job: "payment", Name: "demo", URL: "http://localhost:9000/ok", Method: "GET", TimeoutMS: 1000, IntervalSec: 5, Enabled: true},
	}}
	events := &fakePublisher{}
	api := NewAPIWithEvents(store, events)
	body := bytes.NewBufferString(`{"job":"mysql","interval_sec":10,"timeout_ms":2500}`)
	req := httptest.NewRequest(http.MethodPatch, "/api/targets/7", body)
	req.SetPathValue("id", "7")
	rec := httptest.NewRecorder()

	api.updateTarget(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if store.targets[0].Job != "mysql" || store.targets[0].IntervalSec != 10 || store.targets[0].TimeoutMS != 2500 {
		t.Fatalf("updated target=%#v", store.targets[0])
	}
	if len(events.events) != 1 {
		t.Fatalf("events=%d, want 1", len(events.events))
	}
	if events.events[0].eventType != EventUpdated || events.events[0].targetID != 7 {
		t.Fatalf("event=%#v", events.events[0])
	}
}

func TestDeleteTargetPublishesDeletedEvent(t *testing.T) {
	store := &fakeAPIStore{targets: []model.Target{
		{ID: 7, Job: "payment", Name: "demo", URL: "http://localhost:9000/ok", Method: "GET", TimeoutMS: 1000, IntervalSec: 5, Enabled: true},
	}}
	events := &fakePublisher{}
	api := NewAPIWithEvents(store, events)
	req := httptest.NewRequest(http.MethodDelete, "/api/targets/7", nil)
	req.SetPathValue("id", "7")
	rec := httptest.NewRecorder()

	api.deleteTarget(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(store.targets) != 0 {
		t.Fatalf("targets=%d, want 0", len(store.targets))
	}
	if len(events.events) != 1 {
		t.Fatalf("events=%d, want 1", len(events.events))
	}
	if events.events[0].eventType != EventDeleted || events.events[0].targetID != 7 {
		t.Fatalf("event=%#v", events.events[0])
	}
}

func TestListTargetsFiltersByJob(t *testing.T) {
	store := &fakeAPIStore{targets: []model.Target{
		{ID: 1, Job: "payment", Name: "payment-1", Enabled: true},
		{ID: 2, Job: "mysql", Name: "mysql-1", Enabled: true},
	}}
	api := NewAPI(store)
	req := httptest.NewRequest(http.MethodGet, "/api/targets?job=mysql", nil)
	rec := httptest.NewRecorder()

	api.listTargets(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var targets []model.Target
	if err := json.NewDecoder(rec.Body).Decode(&targets); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(targets) != 1 || targets[0].Job != "mysql" {
		t.Fatalf("targets=%#v", targets)
	}
}

func TestRuntimeAndMetricsEndpoints(t *testing.T) {
	api := NewAPI(&fakeAPIStore{}).
		WithRuntimeSnapshots(
			func() any { return []map[string]any{{"target_id": 1}} },
			func() any { return map[string]any{"active_targets": 1} },
		).
		WithMetricsSnapshot(func() any { return map[string]any{"result_queue_len": 2} })

	for _, tc := range []struct {
		path string
	}{
		{path: "/api/runtime/targets"},
		{path: "/api/runtime/jobs"},
		{path: "/api/metrics"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		api.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d body=%s", tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestSystemStatusEndpoint(t *testing.T) {
	store := &fakeAPIStore{systemState: model.SystemState{Running: false, UpdatedAt: time.Now()}}
	api := NewAPI(store).WithRuntimeSnapshots(
		func() any { return []map[string]any{{"target_id": 1, "target_job": "payment"}} },
		func() any { return map[string]any{} },
	)
	req := httptest.NewRequest(http.MethodGet, "/api/system/status", nil)
	rec := httptest.NewRecorder()

	api.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got["running"] != false || got["active_targets"].(float64) != 1 {
		t.Fatalf("system status=%#v", got)
	}
}

func TestSystemStartStopEndpointsDriveRuntime(t *testing.T) {
	store := &fakeAPIStore{targets: []model.Target{
		{ID: 1, Job: "payment", Name: "payment-1", Enabled: true},
	}}
	running := true
	runtimeCalls := 0
	api := NewAPI(store).
		WithRuntimeSnapshots(
			func() any {
				if !running {
					return []map[string]any{}
				}
				return []map[string]any{{"target_id": 1, "target_job": "payment"}}
			},
			func() any { return map[string]any{} },
		).
		WithSystemRuntime(func(ctx context.Context, next bool) error {
			runtimeCalls++
			running = next
			return nil
		})

	req := httptest.NewRequest(http.MethodPost, "/api/system/stop", nil)
	rec := httptest.NewRecorder()
	api.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("stop status=%d body=%s", rec.Code, rec.Body.String())
	}
	if store.targets[0].Enabled != true {
		t.Fatalf("system stop changed target enabled: %#v", store.targets[0])
	}
	var stopped map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&stopped); err != nil {
		t.Fatalf("decode stopped response: %v", err)
	}
	if stopped["running"] != false || stopped["active_targets"].(float64) != 0 {
		t.Fatalf("stopped=%#v", stopped)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/system/start", nil)
	rec = httptest.NewRecorder()
	api.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", rec.Code, rec.Body.String())
	}
	var started map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&started); err != nil {
		t.Fatalf("decode started response: %v", err)
	}
	if started["running"] != true || started["active_targets"].(float64) != 1 {
		t.Fatalf("started=%#v", started)
	}
	if runtimeCalls != 2 {
		t.Fatalf("runtime calls=%d, want 2", runtimeCalls)
	}
}

func TestJobEnabledPublishesEvents(t *testing.T) {
	store := &fakeAPIStore{targets: []model.Target{
		{ID: 1, Job: "payment", Name: "payment-1", Enabled: true},
		{ID: 2, Job: "payment", Name: "payment-2", Enabled: true},
	}}
	events := &fakePublisher{}
	api := NewAPIWithEvents(store, events)
	req := httptest.NewRequest(http.MethodPatch, "/api/jobs/payment/enabled", bytes.NewBufferString(`{"enabled":false}`))
	req.SetPathValue("job", "payment")
	rec := httptest.NewRecorder()

	api.setJobEnabled(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(events.events) != 2 {
		t.Fatalf("events=%d, want 2", len(events.events))
	}
	if store.targets[0].Enabled || store.targets[1].Enabled {
		t.Fatalf("targets were not disabled: %#v", store.targets)
	}
}

func TestStatsEndpoints(t *testing.T) {
	now := time.Now()
	store := &fakeAPIStore{
		targets: []model.Target{
			{ID: 1, Job: "payment", Name: "payment-1", Enabled: true},
			{ID: 2, Job: "mysql", Name: "mysql-1", Enabled: false},
		},
		results: []model.ProbeResult{
			{TargetID: 1, TargetJob: "payment", Success: true, LatencyMS: 10, CheckedAt: now},
			{TargetID: 1, TargetJob: "payment", Success: false, LatencyMS: 20, CheckedAt: now},
		},
		alerts: []model.Alert{{ID: 1, TargetJob: "payment", Level: "incident", CreatedAt: now}},
	}
	api := NewAPI(store).WithRuntimeSnapshots(
		func() any { return []map[string]any{{"target_job": "payment"}} },
		func() any { return map[string]any{} },
	)

	for _, path := range []string{"/api/stats/overview", "/api/stats/jobs", "/api/stats/targets/1/series"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if strings.Contains(path, "/targets/") {
			req.SetPathValue("id", "1")
		}
		rec := httptest.NewRecorder()
		api.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestDashboardOverviewEndpoint(t *testing.T) {
	now := time.Now()
	store := &fakeAPIStore{
		targets: []model.Target{
			{ID: 1, Job: "payment", Name: "payment-1", Enabled: true},
			{ID: 2, Job: "search", Name: "search-1", Enabled: true},
		},
		results: []model.ProbeResult{
			{TargetID: 1, TargetJob: "payment", Success: false, LatencyMS: 250, CheckedAt: now},
			{TargetID: 2, TargetJob: "search", Success: true, LatencyMS: 20, CheckedAt: now},
		},
		alerts:      []model.Alert{{ID: 1, TargetJob: "payment", Level: "incident", CreatedAt: now}},
		alertEvents: []model.AlertEvent{{ID: 1, EventKey: "payment", Level: "incident", Scope: "payment", LastSeenAt: now}},
	}
	api := NewAPI(store).
		WithRuntimeSnapshots(
			func() any {
				return []map[string]any{{"target_id": 1, "target_job": "payment"}, {"target_id": 2, "target_job": "search"}}
			},
			func() any { return map[string]any{} },
		).
		WithMetricsSnapshot(func() any { return map[string]any{"result_queue_len": 3, "result_queue_capacity": 100} })
	req := httptest.NewRequest(http.MethodGet, "/api/dashboard/overview", nil)
	rec := httptest.NewRecorder()

	api.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got model.DashboardOverview
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Stats.ServiceCount != 2 || got.Stats.ActiveIncidentCount != 1 {
		t.Fatalf("stats=%#v", got.Stats)
	}
	if got.ResultQueueLen != 3 || len(got.TopServices) == 0 || len(got.RecentAlertEvents) != 1 {
		t.Fatalf("overview=%#v", got)
	}
}

func TestDashboardServicesEndpointReturnsPointsOnlyWhenTargetSelected(t *testing.T) {
	now := time.Now()
	store := &fakeAPIStore{
		targets: []model.Target{
			{ID: 1, Job: "payment", Name: "payment-1", URL: "http://localhost/1", Method: "GET", TimeoutMS: 1000, IntervalSec: 10, Enabled: true},
			{ID: 2, Job: "payment", Name: "payment-2", URL: "http://localhost/2", Method: "GET", TimeoutMS: 1000, IntervalSec: 10, Enabled: true},
		},
		results: []model.ProbeResult{
			{TargetID: 1, TargetJob: "payment", Success: true, StatusCode: 200, LatencyMS: 12, CheckedAt: now.Add(-50 * time.Second)},
			{TargetID: 1, TargetJob: "payment", Success: true, StatusCode: 200, LatencyMS: 13, CheckedAt: now.Add(-40 * time.Second)},
			{TargetID: 1, TargetJob: "payment", Success: true, StatusCode: 200, LatencyMS: 14, CheckedAt: now.Add(-30 * time.Second)},
			{TargetID: 1, TargetJob: "payment", Success: true, StatusCode: 200, LatencyMS: 15, CheckedAt: now.Add(-20 * time.Second)},
			{TargetID: 1, TargetJob: "payment", Success: true, StatusCode: 200, LatencyMS: 16, CheckedAt: now.Add(-10 * time.Second)},
			{TargetID: 1, TargetJob: "payment", Success: false, StatusCode: 500, LatencyMS: 20, CheckedAt: now},
			{TargetID: 2, TargetJob: "payment", Success: false, StatusCode: 500, LatencyMS: 18, CheckedAt: now},
		},
	}
	api := NewAPI(store).WithRuntimeSnapshots(
		func() any {
			return []map[string]any{
				{"target_id": 1, "target_job": "payment", "target_name": "payment-1", "last_success": false, "last_status": 500, "last_latency_ms": 20, "last_probe_at": now},
				{"target_id": 2, "target_job": "payment", "target_name": "payment-2", "last_success": false, "last_status": 500, "last_latency_ms": 18, "last_probe_at": now},
			}
		},
		func() any { return map[string]any{} },
	)

	req := httptest.NewRequest(http.MethodGet, "/api/dashboard/services?job=payment", nil)
	rec := httptest.NewRecorder()
	api.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var withoutTarget model.ServiceDashboard
	if err := json.NewDecoder(rec.Body).Decode(&withoutTarget); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(withoutTarget.Instances) != 2 || len(withoutTarget.InstancePoints) != 0 {
		t.Fatalf("without target=%#v", withoutTarget)
	}
	if withoutTarget.Instances[0].TargetID != 2 || withoutTarget.Instances[0].Status != "failing" {
		t.Fatalf("failing instance should sort first: %#v", withoutTarget.Instances)
	}
	if withoutTarget.Instances[1].TargetID != 1 || withoutTarget.Instances[1].Status != "healthy" || withoutTarget.Instances[1].LastSuccess {
		t.Fatalf("window health should not hide latest probe result: %#v", withoutTarget.Instances[1])
	}

	req = httptest.NewRequest(http.MethodGet, "/api/dashboard/services?job=payment&target_id=1", nil)
	rec = httptest.NewRecorder()
	api.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var withTarget model.ServiceDashboard
	if err := json.NewDecoder(rec.Body).Decode(&withTarget); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if withTarget.SelectedInstance == nil || withTarget.SelectedInstance.TargetID != 1 {
		t.Fatalf("selected instance=%#v", withTarget.SelectedInstance)
	}
	if withTarget.SelectedInstance.Status != "healthy" || withTarget.SelectedInstance.LastSuccess {
		t.Fatalf("selected instance status=%#v", withTarget.SelectedInstance)
	}
	if len(withTarget.InstancePoints) != 6 || withTarget.InstancePoints[5].StatusCode != 500 {
		t.Fatalf("points=%#v", withTarget.InstancePoints)
	}
}
