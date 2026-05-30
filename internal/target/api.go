package target

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"gowatch/internal/model"
)

type Store interface {
	CreateTarget(ctx context.Context, target model.Target) (model.Target, error)
	ListTargets(ctx context.Context, enabledOnly bool) ([]model.Target, error)
	SetTargetEnabled(ctx context.Context, id int64, enabled bool) error
}

type API struct {
	store Store
}

func NewAPI(store Store) *API {
	return &API{store: store}
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.healthz)
	mux.HandleFunc("GET /api/targets", a.listTargets)
	mux.HandleFunc("POST /api/targets", a.createTarget)
	mux.HandleFunc("PATCH /api/targets/", a.setEnabled)
	return mux
}

func (a *API) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) listTargets(w http.ResponseWriter, r *http.Request) {
	enabledOnly := r.URL.Query().Get("enabled") == "true"
	targets, err := a.store.ListTargets(r.Context(), enabledOnly)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, targets)
}

type createTargetRequest struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Method      string `json:"method"`
	TimeoutMS   int    `json:"timeout_ms"`
	IntervalSec int    `json:"interval_sec"`
	Enabled     *bool  `json:"enabled"`
}

func (a *API) createTarget(w http.ResponseWriter, r *http.Request) {
	var req createTargetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}

	target, err := normalizeCreateRequest(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := a.store.CreateTarget(r.Context(), target)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

type setEnabledRequest struct {
	Enabled bool `json:"enabled"`
}

func (a *API) setEnabled(w http.ResponseWriter, r *http.Request) {
	id, err := parseTargetID(r.URL.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req setEnabledRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid json: %w", err))
		return
	}

	if err := a.store.SetTargetEnabled(r.Context(), id, req.Enabled); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "enabled": req.Enabled})
}

func normalizeCreateRequest(req createTargetRequest) (model.Target, error) {
	name := strings.TrimSpace(req.Name)
	rawURL := strings.TrimSpace(req.URL)
	if name == "" {
		return model.Target{}, fmt.Errorf("name is required")
	}
	if rawURL == "" {
		return model.Target{}, fmt.Errorf("url is required")
	}
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return model.Target{}, fmt.Errorf("url must be a valid http or https URL")
	}

	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	if method != http.MethodGet && method != http.MethodHead {
		return model.Target{}, fmt.Errorf("method must be GET or HEAD")
	}

	if req.TimeoutMS <= 0 {
		req.TimeoutMS = 2000
	}
	if req.IntervalSec <= 0 {
		req.IntervalSec = 10
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	return model.Target{
		Name:        name,
		URL:         rawURL,
		Method:      method,
		TimeoutMS:   req.TimeoutMS,
		IntervalSec: req.IntervalSec,
		Enabled:     enabled,
	}, nil
}

func parseTargetID(path string) (int64, error) {
	const prefix = "/api/targets/"
	const suffix = "/enabled"
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, suffix) {
		return 0, fmt.Errorf("path must be /api/targets/{id}/enabled")
	}
	raw := strings.TrimSuffix(strings.TrimPrefix(path, prefix), suffix)
	raw = strings.Trim(raw, "/")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid target id")
	}
	return id, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
