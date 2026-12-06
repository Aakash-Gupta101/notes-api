package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
	"github.com/Aakash-Gupta101/notes-api/pkg/response"
)

func newRouter(handlers ...gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Recovery(zap.NewNop()), ErrorHandler(zap.NewNop()))
	r.Use(handlers...)
	return r
}

func do(r *gin.Engine, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestErrorHandlerMapsErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "app error", err: &response.AppError{Status: 418, Code: "teapot", Message: "short and stout"}, wantStatus: 418, wantBody: `{"code":"teapot","message":"short and stout"}`},
		{name: "validation error", err: &model.ValidationError{Field: "title", Message: "is bad"}, wantStatus: 400, wantBody: `{"code":"validation_error","message":"invalid input","details":{"title":"is bad"}}`},
		{name: "note not found", err: model.ErrNotFound, wantStatus: 404, wantBody: `{"code":"not_found","message":"note not found"}`},
		{name: "user not found", err: model.ErrUserNotFound, wantStatus: 404, wantBody: `{"code":"not_found","message":"user not found"}`},
		{name: "email taken", err: model.ErrEmailTaken, wantStatus: 409, wantBody: `{"code":"email_taken","message":"email already registered"}`},
		{name: "forbidden", err: model.ErrForbidden, wantStatus: 403, wantBody: `{"code":"forbidden","message":"you do not have access to this note"}`},
		{name: "bad refresh token", err: model.ErrInvalidRefreshToken, wantStatus: 401, wantBody: `{"code":"invalid_refresh_token","message":"invalid or expired refresh token"}`},
		{name: "bad credentials", err: model.ErrInvalidCredentials, wantStatus: 401, wantBody: `{"code":"invalid_credentials","message":"invalid email or password"}`},
		{name: "unknown error hides details", err: errors.New("pq: connection refused"), wantStatus: 500, wantBody: `{"code":"internal_error","message":"internal server error"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRouter()
			r.GET("/x", func(c *gin.Context) { c.Error(tt.err) })
			w := do(r, http.MethodGet, "/x", nil)
			if w.Code != tt.wantStatus || w.Body.String() != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", w.Code, w.Body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}

func TestRecoveryReturnsStandard500(t *testing.T) {
	r := newRouter()
	r.GET("/panic", func(c *gin.Context) { panic("boom") })
	r.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })

	w := do(r, http.MethodGet, "/panic", nil)
	if w.Code != 500 || w.Body.String() != `{"code":"internal_error","message":"internal server error"}` {
		t.Errorf("got %d %s", w.Code, w.Body)
	}
	if w := do(r, http.MethodGet, "/ok", nil); w.Code != 200 {
		t.Errorf("after panic got %d, want 200", w.Code)
	}
}

type fakeParser struct{}

func (fakeParser) ParseAccessToken(token string) (uint, string, error) {
	if token != "good" {
		return 0, "", errors.New("bad token")
	}
	return 7, "admin", nil
}

func TestAuthRequiredAndRequireRole(t *testing.T) {
	r := newRouter()
	r.GET("/me", AuthRequired(fakeParser{}), func(c *gin.Context) {
		c.String(http.StatusOK, "%d %s", c.GetUint(UserIDKey), c.GetString(RoleKey))
	})
	r.GET("/admin", AuthRequired(fakeParser{}), RequireRole("admin"), func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/super", AuthRequired(fakeParser{}), RequireRole("super"), func(c *gin.Context) { c.Status(http.StatusOK) })

	tests := []struct {
		name       string
		path       string
		header     string
		wantStatus int
	}{
		{name: "no header", path: "/me", header: "", wantStatus: 401},
		{name: "wrong scheme", path: "/me", header: "Basic good", wantStatus: 401},
		{name: "bad token", path: "/me", header: "Bearer bad", wantStatus: 401},
		{name: "good token", path: "/me", header: "Bearer good", wantStatus: 200},
		{name: "right role", path: "/admin", header: "Bearer good", wantStatus: 200},
		{name: "wrong role", path: "/super", header: "Bearer good", wantStatus: 403},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := do(r, http.MethodGet, tt.path, map[string]string{"Authorization": tt.header})
			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
	if w := do(r, http.MethodGet, "/me", map[string]string{"Authorization": "Bearer good"}); w.Body.String() != "7 admin" {
		t.Errorf("context values = %q, want \"7 admin\"", w.Body)
	}
}

func TestRateLimitSixthRequestGets429(t *testing.T) {
	r := newRouter(RateLimit(5))
	r.POST("/login", func(c *gin.Context) { c.Status(http.StatusOK) })

	for i := 1; i <= 5; i++ {
		if w := do(r, http.MethodPost, "/login", nil); w.Code != 200 {
			t.Fatalf("request %d: status %d, want 200", i, w.Code)
		}
	}
	w := do(r, http.MethodPost, "/login", nil)
	if w.Code != http.StatusTooManyRequests || !strings.Contains(w.Body.String(), `"code":"rate_limited"`) {
		t.Errorf("6th request: got %d %s, want 429 rate_limited", w.Code, w.Body)
	}
}

func TestRateLimitIsPerIP(t *testing.T) {
	r := newRouter(RateLimit(1))
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, ip := range []string{"10.0.0.1:1234", "10.0.0.2:1234"} {
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.RemoteAddr = ip
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Errorf("first request from %s: status %d, want 200", ip, w.Code)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	r := newRouter(SecurityHeaders())
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })
	w := do(r, http.MethodGet, "/x", nil)

	want := map[string]string{
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"Referrer-Policy":           "no-referrer",
		"Content-Security-Policy":   "default-src 'none'; frame-ancestors 'none'",
		"Strict-Transport-Security": "max-age=63072000; includeSubDomains",
	}
	for k, v := range want {
		if got := w.Header().Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
}

func TestCORS(t *testing.T) {
	r := newRouter(CORS([]string{"http://localhost:3000"}))
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	preflight := map[string]string{"Origin": "http://localhost:3000", "Access-Control-Request-Method": "POST"}
	w := do(r, http.MethodOptions, "/x", preflight)
	if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" || w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Errorf("allowed preflight: %d %v", w.Code, w.Header())
	}

	preflight["Origin"] = "http://evil.example"
	w = do(r, http.MethodOptions, "/x", preflight)
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("other origin got CORS headers: %v", w.Header())
	}
}

func TestRequestIDAndLogger(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	r := newRouter(RequestID(), RequestLogger(zap.New(core)))
	r.GET("/x", func(c *gin.Context) {
		c.Set(UserIDKey, uint(7))
		c.Status(http.StatusTeapot)
	})

	w := do(r, http.MethodGet, "/x", nil)
	id := w.Header().Get(RequestIDHeader)
	if id == "" {
		t.Fatal("no X-Request-ID header")
	}
	if second := do(r, http.MethodGet, "/x", nil).Header().Get(RequestIDHeader); second == id {
		t.Error("two requests got the same ID")
	}

	entries := logs.All()
	if len(entries) != 2 {
		t.Fatalf("got %d log lines, want 2", len(entries))
	}
	fields := entries[0].ContextMap()
	if fields["request_id"] != id || fields["method"] != "GET" || fields["path"] != "/x" || fields["status"] != int64(418) || fields["user_id"] != uint64(7) {
		t.Errorf("log fields = %v", fields)
	}
	if _, ok := fields["latency"]; !ok {
		t.Error("no latency field")
	}
}
