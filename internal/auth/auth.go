package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"gowatch/internal/config"
)

const (
	sessionCookieName = "gowatch_session"
	csrfHeaderName    = "X-CSRF-Token"
)

type contextKey string

const sessionContextKey contextKey = "gowatch_session"

type Manager struct {
	enabled      bool
	username     string
	password     string
	passwordHash string
	secret       []byte
	ttl          time.Duration
	cookieSecure bool
	now          func() time.Time
}

type Session struct {
	Username string `json:"username"`
	Expires  int64  `json:"expires"`
	CSRF     string `json:"csrf"`
	Nonce    string `json:"nonce"`
}

type LoginResponse struct {
	Username  string `json:"username"`
	CSRFToken string `json:"csrf_token"`
}

func NewManager(cfg config.Auth) (*Manager, error) {
	if !cfg.Enabled {
		return &Manager{enabled: false, now: time.Now}, nil
	}
	if strings.TrimSpace(cfg.AdminUsername) == "" {
		return nil, errors.New("admin username is required")
	}
	if strings.TrimSpace(cfg.AdminPassword) == "" && strings.TrimSpace(cfg.AdminPasswordHash) == "" {
		return nil, errors.New("admin password or password hash is required")
	}
	if len(cfg.SessionSecret) < 32 {
		return nil, errors.New("session secret must be at least 32 characters")
	}
	if cfg.SessionTTLMinutes <= 0 {
		cfg.SessionTTLMinutes = 480
	}
	return &Manager{
		enabled:      true,
		username:     strings.TrimSpace(cfg.AdminUsername),
		password:     cfg.AdminPassword,
		passwordHash: cfg.AdminPasswordHash,
		secret:       []byte(cfg.SessionSecret),
		ttl:          cfg.SessionTTL(),
		cookieSecure: cfg.CookieSecure,
		now:          time.Now,
	}, nil
}

func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password is required")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (m *Manager) Enabled() bool {
	return m != nil && m.enabled
}

func (m *Manager) Handler(next http.Handler) http.Handler {
	if !m.Enabled() {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isPublicPath(r.URL.Path) || !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		session, err := m.SessionFromRequest(r)
		if err != nil {
			writeAuthError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if requiresCSRF(r.Method) && subtle.ConstantTimeCompare([]byte(r.Header.Get(csrfHeaderName)), []byte(session.CSRF)) != 1 {
			writeAuthError(w, http.StatusForbidden, "invalid csrf token")
			return
		}
		ctx := context.WithValue(r.Context(), sessionContextKey, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *Manager) AuthHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/login", m.login)
	mux.HandleFunc("GET /api/auth/me", m.me)
	mux.HandleFunc("POST /api/auth/logout", m.logout)
	return mux
}

func (m *Manager) login(w http.ResponseWriter, r *http.Request) {
	if !m.Enabled() {
		writeJSON(w, http.StatusOK, LoginResponse{Username: "disabled"})
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAuthError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Username != m.username || !m.validPassword(req.Password) {
		writeAuthError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	session, value, err := m.newSession()
	if err != nil {
		writeAuthError(w, http.StatusInternalServerError, "create session failed")
		return
	}
	http.SetCookie(w, m.cookie(value, time.Unix(session.Expires, 0)))
	writeJSON(w, http.StatusOK, LoginResponse{Username: session.Username, CSRFToken: session.CSRF})
}

func (m *Manager) validPassword(password string) bool {
	if m.passwordHash != "" {
		return bcrypt.CompareHashAndPassword([]byte(m.passwordHash), []byte(password)) == nil
	}
	return subtle.ConstantTimeCompare([]byte(password), []byte(m.password)) == 1
}

func (m *Manager) me(w http.ResponseWriter, r *http.Request) {
	if !m.Enabled() {
		writeJSON(w, http.StatusOK, LoginResponse{Username: "disabled"})
		return
	}
	session, err := m.SessionFromRequest(r)
	if err != nil {
		writeAuthError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	writeJSON(w, http.StatusOK, LoginResponse{Username: session.Username, CSRFToken: session.CSRF})
}

func (m *Manager) logout(w http.ResponseWriter, r *http.Request) {
	if m.Enabled() {
		session, err := m.SessionFromRequest(r)
		if err != nil {
			writeAuthError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get(csrfHeaderName)), []byte(session.CSRF)) != 1 {
			writeAuthError(w, http.StatusForbidden, "invalid csrf token")
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   m != nil && m.cookieSecure,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (m *Manager) SessionFromRequest(r *http.Request) (Session, error) {
	if !m.Enabled() {
		return Session{}, nil
	}
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return Session{}, err
	}
	payload, err := m.verify(cookie.Value)
	if err != nil {
		return Session{}, err
	}
	var session Session
	if err := json.Unmarshal(payload, &session); err != nil {
		return Session{}, err
	}
	if session.Username != m.username {
		return Session{}, errors.New("session username mismatch")
	}
	if session.Expires <= m.now().Unix() {
		return Session{}, errors.New("session expired")
	}
	if session.CSRF == "" || session.Nonce == "" {
		return Session{}, errors.New("invalid session")
	}
	return session, nil
}

func (m *Manager) newSession() (Session, string, error) {
	session := Session{
		Username: m.username,
		Expires:  m.now().Add(m.ttl).Unix(),
		CSRF:     randomToken(),
		Nonce:    randomToken(),
	}
	payload, err := json.Marshal(session)
	if err != nil {
		return Session{}, "", err
	}
	return session, m.sign(payload), nil
}

func (m *Manager) sign(payload []byte) string {
	body := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(body))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return body + "." + sig
}

func (m *Manager) verify(value string) ([]byte, error) {
	body, sig, ok := strings.Cut(value, ".")
	if !ok || body == "" || sig == "" {
		return nil, errors.New("invalid session value")
	}
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(body))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(sig), []byte(expected)) != 1 {
		return nil, errors.New("invalid session signature")
	}
	return base64.RawURLEncoding.DecodeString(body)
}

func (m *Manager) cookie(value string, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   m.cookieSecure,
	}
}

func isPublicPath(path string) bool {
	return path == "/healthz" || strings.HasPrefix(path, "/api/auth/")
}

func requiresCSRF(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func randomToken() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("crypto random failed: %v", err))
	}
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeAuthError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
