package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/Aakash-Gupta101/notes-api/internal/middleware"
)

type fakePinger struct {
	err error
}

func (p fakePinger) PingContext(ctx context.Context) error {
	return p.err
}

func TestHealthEndpoints(t *testing.T) {
	tests := []struct {
		name       string
		dbErr      error
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "healthz with db up", path: "/healthz", wantStatus: 200, wantBody: `{"status":"ok"}`},
		{name: "healthz with db down", dbErr: errors.New("connection refused"), path: "/healthz", wantStatus: 200, wantBody: `{"status":"ok"}`},
		{name: "readyz with db up", path: "/readyz", wantStatus: 200, wantBody: `{"status":"ok"}`},
		{name: "readyz with db down", dbErr: errors.New("connection refused"), path: "/readyz", wantStatus: 503, wantBody: `{"code":"not_ready","message":"database unavailable"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()
			r.Use(middleware.ErrorHandler(zap.NewNop()))
			NewHealthHandler(fakePinger{err: tt.dbErr}).RegisterRoutes(r)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if w.Code != tt.wantStatus || w.Body.String() != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", w.Code, w.Body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}
