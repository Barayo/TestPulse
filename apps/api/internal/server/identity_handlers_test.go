package server

import (
	"crypto/tls"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Barayo/TestPulse/apps/api/internal/domain"
)

// setSessionCookie/clearSessionCookie must mark the cookie Secure whenever
// the request reached the app over HTTPS — either terminated by the Go
// process itself (r.TLS != nil, local/dev) or by a reverse proxy in front
// of it (X-Forwarded-Proto: https, the real testpulse.fly.dev deployment:
// fly.toml sets force_https with a plain-HTTP internal_port, so r.TLS is
// always nil there and the proxy header is the only signal available).
// Checking r.TLS alone silently served the session cookie without Secure
// in production (backlog #112).
func TestSessionCookieSecure(t *testing.T) {
	sess := domain.Session{ID: "sekret", UserID: "u1", ExpiresAt: time.Now().Add(time.Hour)}

	cases := []struct {
		name           string
		tls            bool
		forwardedProto string
		wantSecure     bool
	}{
		{name: "plain HTTP, no proxy header", tls: false, forwardedProto: "", wantSecure: false},
		{name: "TLS terminated by the Go process itself", tls: true, forwardedProto: "", wantSecure: true},
		{name: "TLS terminated by a reverse proxy (Fly.io)", tls: false, forwardedProto: "https", wantSecure: true},
		{name: "proxy header present but explicitly http", tls: false, forwardedProto: "http", wantSecure: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
			if tc.tls {
				req.TLS = &tls.ConnectionState{}
			}
			if tc.forwardedProto != "" {
				req.Header.Set("X-Forwarded-Proto", tc.forwardedProto)
			}

			rec := httptest.NewRecorder()
			setSessionCookie(rec, req, sess)

			cookies := rec.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatalf("got %d cookies, want 1", len(cookies))
			}
			if cookies[0].Secure != tc.wantSecure {
				t.Errorf("Secure = %v, want %v", cookies[0].Secure, tc.wantSecure)
			}
		})
	}
}

// TestForgotPasswordConsumesPerEmailBucketRegardlessOfAccountExistence
// (#273): the per-email throttle must gate h.svc.ForgotPassword
// unconditionally — before any account-existence check — so a
// nonexistent email's bucket fills up exactly the same as a real one's.
// If a future change special-cased "skip the limiter for an email with
// no account" (impossible to even know without looking it up first),
// that check itself would become a new enumeration side-channel. Here
// the bucket is pre-exhausted directly (not via HTTP) for an
// obviously-nonexistent email, then the handler is called with h.svc
// left nil: a nil-pointer panic would mean the throttle failed to
// short-circuit and the code fell through to a real service call.
func TestForgotPasswordConsumesPerEmailBucketRegardlessOfAccountExistence(t *testing.T) {
	h := &api{logger: slog.New(slog.DiscardHandler), forgotPasswordEmailLimiter: newLoginRateLimiter(1, 1)}

	const email = "definitely-nobody@example.invalid"
	if !h.forgotPasswordEmailLimiter.allow(normalizeEmailKey(email)) {
		t.Fatal("first allow() call should succeed (burst 1) — test setup is wrong")
	}
	// Bucket is now exhausted for this email; h.svc is nil, so a panic
	// below would mean forgotPassword didn't actually short-circuit.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/forgot-password",
		strings.NewReader(`{"email":"`+email+`"}`))
	rec := httptest.NewRecorder()

	h.forgotPassword(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 even when the per-email throttle trips", rec.Code)
	}
}

func TestClearSessionCookieSecure(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set("X-Forwarded-Proto", "https")

	rec := httptest.NewRecorder()
	clearSessionCookie(rec, req)

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	if !cookies[0].Secure {
		t.Error("clearSessionCookie did not honor X-Forwarded-Proto: https")
	}
}
