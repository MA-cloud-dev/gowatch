package worker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gowatch/internal/model"
)

func TestProbeSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	got := probeWithClient(context.Background(), model.Target{
		ID:        1,
		Name:      "ok",
		URL:       server.URL,
		Method:    http.MethodGet,
		TimeoutMS: 1000,
	}, server.Client())

	if !got.Success {
		t.Fatalf("success=false, error=%q", got.ErrorMsg)
	}
	if got.StatusCode != http.StatusNoContent {
		t.Fatalf("status=%d, want %d", got.StatusCode, http.StatusNoContent)
	}
}

func TestProbeHTTPFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	got := probeWithClient(context.Background(), model.Target{
		ID:        1,
		Name:      "bad",
		URL:       server.URL,
		Method:    http.MethodGet,
		TimeoutMS: 1000,
	}, server.Client())

	if got.Success {
		t.Fatal("success=true, want false")
	}
	if got.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status=%d, want %d", got.StatusCode, http.StatusInternalServerError)
	}
	if got.ErrorMsg == "" {
		t.Fatal("error message is empty")
	}
}

func TestProbeTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	got := probeWithClient(context.Background(), model.Target{
		ID:        1,
		Name:      "timeout",
		URL:       server.URL,
		Method:    http.MethodGet,
		TimeoutMS: 20,
	}, server.Client())

	if got.Success {
		t.Fatal("success=true, want timeout failure")
	}
	if got.StatusCode != 0 {
		t.Fatalf("status=%d, want 0", got.StatusCode)
	}
	if got.ErrorMsg == "" {
		t.Fatal("error message is empty")
	}
}

func TestProbeRejectsLoopbackTarget(t *testing.T) {
	got := Probe(context.Background(), model.Target{
		ID:        1,
		Name:      "loopback",
		URL:       "http://127.0.0.1:1",
		Method:    http.MethodGet,
		TimeoutMS: 1000,
	})

	if got.Success {
		t.Fatal("success=true, want SSRF rejection")
	}
	if got.ErrorMsg == "" {
		t.Fatal("error message is empty")
	}
}
