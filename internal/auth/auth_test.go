package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"gowatch/internal/config"
)

func testManager(t *testing.T) *Manager {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("generate hash: %v", err)
	}
	manager, err := NewManager(config.Auth{
		Enabled:           true,
		AdminUsername:     "admin",
		AdminPasswordHash: string(hash),
		SessionSecret:     strings.Repeat("s", 32),
		SessionTTLMinutes: 10,
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	return manager
}

func TestAuthMiddlewareRequiresSession(t *testing.T) {
	manager := testManager(t)
	handler := manager.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/targets", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d, want 401", rec.Code)
	}
}

func TestAuthMiddlewareAllowsStaticFrontendWithoutSession(t *testing.T) {
	manager := testManager(t)
	handler := manager.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200", rec.Code)
	}
}

func TestLoginMeAndLogoutFlow(t *testing.T) {
	manager := testManager(t)
	authHandler := manager.AuthHandler()

	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":"admin","password":"secret"}`))
	loginRec := httptest.NewRecorder()
	authHandler.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", loginRec.Code, loginRec.Body.String())
	}
	cookies := loginRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("login did not set cookie")
	}
	session, err := manager.SessionFromRequest(requestWithCookies(http.MethodGet, "/api/auth/me", cookies))
	if err != nil {
		t.Fatalf("session from cookie: %v", err)
	}

	protected := manager.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	req := requestWithCookies(http.MethodGet, "/api/targets", cookies)
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("protected GET status=%d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = requestWithCookies(http.MethodPost, "/api/targets", cookies)
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("protected POST without csrf status=%d, want 403", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = requestWithCookies(http.MethodPost, "/api/targets", cookies)
	req.Header.Set(csrfHeaderName, session.CSRF)
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("protected POST with csrf status=%d", rec.Code)
	}

	logoutReq := requestWithCookies(http.MethodPost, "/api/auth/logout", cookies)
	logoutReq.Header.Set(csrfHeaderName, session.CSRF)
	logoutRec := httptest.NewRecorder()
	authHandler.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("logout status=%d body=%s", logoutRec.Code, logoutRec.Body.String())
	}
}

func TestLoginAcceptsPlainConfigPassword(t *testing.T) {
	manager, err := NewManager(config.Auth{
		Enabled:           true,
		AdminUsername:     "admin",
		AdminPassword:     "plain-secret",
		SessionSecret:     strings.Repeat("s", 32),
		SessionTTLMinutes: 10,
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":"admin","password":"plain-secret"}`))
	rec := httptest.NewRecorder()
	manager.AuthHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRejectsExpiredAndTamperedSessions(t *testing.T) {
	manager := testManager(t)
	session, value, err := manager.newSession()
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	manager.now = func() time.Time { return time.Unix(session.Expires+1, 0) }
	if _, err := manager.SessionFromRequest(requestWithCookies(http.MethodGet, "/api/targets", []*http.Cookie{{Name: sessionCookieName, Value: value}})); err == nil {
		t.Fatal("expected expired session error")
	}

	manager = testManager(t)
	if _, err := manager.SessionFromRequest(requestWithCookies(http.MethodGet, "/api/targets", []*http.Cookie{{Name: sessionCookieName, Value: value + "x"}})); err == nil {
		t.Fatal("expected tampered session error")
	}
}

func requestWithCookies(method string, path string, cookies []*http.Cookie) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	return req
}
