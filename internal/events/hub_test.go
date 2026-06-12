package events

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestHubStreamsPublishedEvents(t *testing.T) {
	hub := NewHub()
	writer := &streamRecorder{header: http.Header{}}
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "/api/events", nil)

	done := make(chan struct{})
	go func() {
		defer close(done)
		hub.ServeHTTP(writer, req)
	}()

	waitForText(t, writer, "event: connected")
	hub.Publish("alert.detail", map[string]string{"message": "test"})
	waitForText(t, writer, "event: alert.detail")
	waitForText(t, writer, `"message":"test"`)

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stream did not close after request cancellation")
	}
}

type streamRecorder struct {
	mu     sync.Mutex
	header http.Header
	body   strings.Builder
	status int
}

func (r *streamRecorder) Header() http.Header {
	return r.header
}

func (r *streamRecorder) Write(data []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.body.Write(data)
}

func (r *streamRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
}

func (r *streamRecorder) Flush() {}

func (r *streamRecorder) text() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.body.String()
}

func waitForText(t *testing.T, recorder *streamRecorder, want string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(recorder.text(), want) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("stream did not include %q: %q", want, recorder.text())
}
