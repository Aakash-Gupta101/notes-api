package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/Aakash-Gupta101/notes-api/internal/middleware"
	"github.com/Aakash-Gupta101/notes-api/internal/model"
	"github.com/Aakash-Gupta101/notes-api/internal/service"
	"github.com/Aakash-Gupta101/notes-api/pkg/response"
)

const (
	testSecret   = "test-secret"
	testPassword = "password123"
	validRefresh = "valid-refresh-token"
)

func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	users := newFakeUserRepo()
	for _, u := range []model.User{
		{Email: "ann@example.com", Role: "user"},
		{Email: "bob@example.com", Role: "user"},
		{Email: "admin@example.com", Role: "admin"},
	} {
		u.PasswordHash = string(hash)
		_ = users.Create(t.Context(), &u)
	}
	tokens := newFakeRefreshTokenRepo()
	sum := sha256.Sum256([]byte(validRefresh))
	_ = tokens.Create(t.Context(), &model.RefreshToken{UserID: 1, TokenHash: hex.EncodeToString(sum[:]), ExpiresAt: time.Now().Add(time.Hour)})
	notes := newFakeNoteRepo(model.Note{UserID: 1, Title: "Ann's note", Priority: "medium"})

	authSvc := service.NewAuthService(users, tokens, testSecret)
	userSvc := service.NewUserService(users)
	authRequired := middleware.AuthRequired(authSvc)

	r := gin.New()
	r.Use(middleware.Recovery(zap.NewNop()), middleware.ErrorHandler(zap.NewNop()))
	r.NoRoute(RouteNotFound)
	api := r.Group("/api/v1")
	NewAuthHandler(authSvc, userSvc).RegisterRoutes(api, authRequired, func(c *gin.Context) { c.Next() })
	NewNoteHandler(service.NewNoteService(notes)).RegisterRoutes(api.Group("", authRequired))
	NewAdminHandler(userSvc).RegisterRoutes(api.Group("/admin", authRequired, middleware.RequireRole("admin")))
	return r
}

func tokenFor(t *testing.T, userID uint, role string) string {
	t.Helper()
	claims := service.Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(userID), 10),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

type apiCase struct {
	name       string
	method     string
	path       string
	user       uint
	role       string
	body       string
	wantStatus int
	wantCode   string
}

func runCases(t *testing.T, cases []apiCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newTestRouter(t)
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			if tc.user != 0 {
				req.Header.Set("Authorization", "Bearer "+tokenFor(t, tc.user, tc.role))
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", w.Code, tc.wantStatus, w.Body)
			}
			if tc.wantCode == "" {
				return
			}
			var got response.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("body is not an error response: %s", w.Body)
			}
			if got.Code != tc.wantCode {
				t.Errorf("code = %q, want %q", got.Code, tc.wantCode)
			}
		})
	}
}

const (
	ann   uint = 1
	bob   uint = 2
	admin uint = 3
)

func TestNoteEndpoints(t *testing.T) {
	runCases(t, []apiCase{
		{name: "create 201", method: "POST", path: "/api/v1/notes", user: ann, role: "user", body: `{"title":"Learn Go","priority":"high"}`, wantStatus: 201},
		{name: "create 400 short title", method: "POST", path: "/api/v1/notes", user: ann, role: "user", body: `{"title":"x"}`, wantStatus: 400, wantCode: "validation_error"},
		{name: "create 400 blank title", method: "POST", path: "/api/v1/notes", user: ann, role: "user", body: `{"title":"   "}`, wantStatus: 400, wantCode: "validation_error"},
		{name: "create 400 bad priority", method: "POST", path: "/api/v1/notes", user: ann, role: "user", body: `{"title":"Learn Go","priority":"urgent"}`, wantStatus: 400, wantCode: "validation_error"},
		{name: "create 400 broken json", method: "POST", path: "/api/v1/notes", user: ann, role: "user", body: `{"title":`, wantStatus: 400, wantCode: "validation_error"},
		{name: "create 401", method: "POST", path: "/api/v1/notes", body: `{"title":"Learn Go"}`, wantStatus: 401, wantCode: "unauthorized"},

		{name: "list 200", method: "GET", path: "/api/v1/notes?search=ann&sort=title", user: ann, role: "user", wantStatus: 200},
		{name: "list 400 bad sort", method: "GET", path: "/api/v1/notes?sort=title%3B%20DROP%20TABLE%20notes", user: ann, role: "user", wantStatus: 400, wantCode: "validation_error"},
		{name: "list 401", method: "GET", path: "/api/v1/notes", wantStatus: 401, wantCode: "unauthorized"},

		{name: "get 200", method: "GET", path: "/api/v1/notes/1", user: ann, role: "user", wantStatus: 200},
		{name: "get 400", method: "GET", path: "/api/v1/notes/abc", user: ann, role: "user", wantStatus: 400, wantCode: "invalid_id"},
		{name: "get 401", method: "GET", path: "/api/v1/notes/1", wantStatus: 401, wantCode: "unauthorized"},
		{name: "get 403", method: "GET", path: "/api/v1/notes/1", user: bob, role: "user", wantStatus: 403, wantCode: "forbidden"},
		{name: "get 404", method: "GET", path: "/api/v1/notes/99", user: ann, role: "user", wantStatus: 404, wantCode: "not_found"},

		{name: "update 200", method: "PUT", path: "/api/v1/notes/1", user: ann, role: "user", body: `{"title":"Updated"}`, wantStatus: 200},
		{name: "update 400 body", method: "PUT", path: "/api/v1/notes/1", user: ann, role: "user", body: `{"title":"x"}`, wantStatus: 400, wantCode: "validation_error"},
		{name: "update 400 id", method: "PUT", path: "/api/v1/notes/0", user: ann, role: "user", body: `{"title":"Updated"}`, wantStatus: 400, wantCode: "invalid_id"},
		{name: "update 401", method: "PUT", path: "/api/v1/notes/1", body: `{"title":"Updated"}`, wantStatus: 401, wantCode: "unauthorized"},
		{name: "update 403", method: "PUT", path: "/api/v1/notes/1", user: bob, role: "user", body: `{"title":"Hacked"}`, wantStatus: 403, wantCode: "forbidden"},
		{name: "update 404", method: "PUT", path: "/api/v1/notes/99", user: ann, role: "user", body: `{"title":"Updated"}`, wantStatus: 404, wantCode: "not_found"},

		{name: "delete 204", method: "DELETE", path: "/api/v1/notes/1", user: ann, role: "user", wantStatus: 204},
		{name: "delete 204 admin", method: "DELETE", path: "/api/v1/notes/1", user: admin, role: "admin", wantStatus: 204},
		{name: "delete 400", method: "DELETE", path: "/api/v1/notes/abc", user: ann, role: "user", wantStatus: 400, wantCode: "invalid_id"},
		{name: "delete 401", method: "DELETE", path: "/api/v1/notes/1", wantStatus: 401, wantCode: "unauthorized"},
		{name: "delete 403", method: "DELETE", path: "/api/v1/notes/1", user: bob, role: "user", wantStatus: 403, wantCode: "forbidden"},
		{name: "delete 404", method: "DELETE", path: "/api/v1/notes/99", user: ann, role: "user", wantStatus: 404, wantCode: "not_found"},
	})
}

func TestAuthEndpoints(t *testing.T) {
	runCases(t, []apiCase{
		{name: "register 201", method: "POST", path: "/api/v1/auth/register", body: `{"email":"new@example.com","password":"password123"}`, wantStatus: 201},
		{name: "register 400", method: "POST", path: "/api/v1/auth/register", body: `{"email":"nope","password":"short"}`, wantStatus: 400, wantCode: "validation_error"},
		{name: "register 409", method: "POST", path: "/api/v1/auth/register", body: `{"email":"ann@example.com","password":"password123"}`, wantStatus: 409, wantCode: "email_taken"},

		{name: "login 200", method: "POST", path: "/api/v1/auth/login", body: `{"email":"ann@example.com","password":"password123"}`, wantStatus: 200},
		{name: "login 400", method: "POST", path: "/api/v1/auth/login", body: `{"email":"ann@example.com"}`, wantStatus: 400, wantCode: "validation_error"},
		{name: "login 401 wrong password", method: "POST", path: "/api/v1/auth/login", body: `{"email":"ann@example.com","password":"wrong-pass"}`, wantStatus: 401, wantCode: "invalid_credentials"},
		{name: "login 401 unknown email", method: "POST", path: "/api/v1/auth/login", body: `{"email":"ghost@example.com","password":"password123"}`, wantStatus: 401, wantCode: "invalid_credentials"},

		{name: "refresh 200", method: "POST", path: "/api/v1/auth/refresh", body: `{"refresh_token":"` + validRefresh + `"}`, wantStatus: 200},
		{name: "refresh 400", method: "POST", path: "/api/v1/auth/refresh", body: `{}`, wantStatus: 400, wantCode: "validation_error"},
		{name: "refresh 401", method: "POST", path: "/api/v1/auth/refresh", body: `{"refresh_token":"unknown"}`, wantStatus: 401, wantCode: "invalid_refresh_token"},

		{name: "logout 204", method: "POST", path: "/api/v1/auth/logout", body: `{"refresh_token":"` + validRefresh + `"}`, wantStatus: 204},
		{name: "logout 400", method: "POST", path: "/api/v1/auth/logout", body: `{}`, wantStatus: 400, wantCode: "validation_error"},
		{name: "logout 401", method: "POST", path: "/api/v1/auth/logout", body: `{"refresh_token":"unknown"}`, wantStatus: 401, wantCode: "invalid_refresh_token"},

		{name: "me 200", method: "GET", path: "/api/v1/auth/me", user: ann, role: "user", wantStatus: 200},
		{name: "me 401", method: "GET", path: "/api/v1/auth/me", wantStatus: 401, wantCode: "unauthorized"},
		{name: "me 404 deleted user", method: "GET", path: "/api/v1/auth/me", user: 99, role: "user", wantStatus: 404, wantCode: "not_found"},

		{name: "admin users 200", method: "GET", path: "/api/v1/admin/users", user: admin, role: "admin", wantStatus: 200},
		{name: "admin users 401", method: "GET", path: "/api/v1/admin/users", wantStatus: 401, wantCode: "unauthorized"},
		{name: "admin users 403", method: "GET", path: "/api/v1/admin/users", user: ann, role: "user", wantStatus: 403, wantCode: "forbidden"},

		{name: "unknown route 404", method: "GET", path: "/api/v1/nope", wantStatus: 404, wantCode: "not_found"},
	})
}

func TestBadTokens(t *testing.T) {
	expired := func() string {
		claims := service.Claims{Role: "user", RegisteredClaims: jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))}}
		s, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
		return s
	}()
	wrongKey := func() string {
		claims := service.Claims{Role: "user", RegisteredClaims: jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))}}
		s, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("other-secret"))
		return s
	}()
	tests := []struct {
		name   string
		header string
	}{
		{name: "missing", header: ""},
		{name: "not bearer", header: "Token " + tokenFor(t, ann, "user")},
		{name: "empty bearer", header: "Bearer "},
		{name: "garbage", header: "Bearer abc.def.ghi"},
		{name: "expired", header: "Bearer " + expired},
		{name: "wrong signature", header: "Bearer " + wrongKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newTestRouter(t)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", w.Code)
			}
		})
	}
}

func TestOtherUserNeverSeesNoteInList(t *testing.T) {
	r := newTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/notes", nil)
	req.Header.Set("Authorization", "Bearer "+tokenFor(t, bob, "user"))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Errorf("got %d %s, want 200 []", w.Code, w.Body)
	}
}
