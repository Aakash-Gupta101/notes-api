package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

const testSecret = "test-secret"

func newTestAuthService(t *testing.T) *AuthService {
	t.Helper()
	svc := NewAuthService(newFakeUserRepo(), newFakeRefreshTokenRepo(), testSecret)
	svc.cost = bcrypt.MinCost
	if _, err := svc.Register(context.Background(), "ann@example.com", "password123"); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return svc
}

func login(t *testing.T, svc *AuthService) Tokens {
	t.Helper()
	tokens, err := svc.Login(context.Background(), "ann@example.com", "password123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	return tokens
}

func TestNewAuthServiceUsesCost12(t *testing.T) {
	if got := NewAuthService(newFakeUserRepo(), newFakeRefreshTokenRepo(), testSecret).cost; got != 12 {
		t.Errorf("cost = %d, want 12", got)
	}
}

func TestAuthServiceRegister(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr error
	}{
		{name: "success", email: "bob@example.com", wantErr: nil},
		{name: "duplicate email", email: "ann@example.com", wantErr: model.ErrEmailTaken},
		{name: "duplicate email in other case", email: " ANN@example.com ", wantErr: model.ErrEmailTaken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestAuthService(t)
			user, err := svc.Register(context.Background(), tt.email, "password123")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if user.Role != "user" {
				t.Errorf("role = %q, want user", user.Role)
			}
			if user.PasswordHash == "password123" {
				t.Error("password stored in plain text")
			}
		})
	}
}

func TestAuthServiceLogin(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{name: "success", email: "ann@example.com", password: "password123", wantErr: nil},
		{name: "wrong password", email: "ann@example.com", password: "wrong-password", wantErr: model.ErrInvalidCredentials},
		{name: "unknown email", email: "nobody@example.com", password: "password123", wantErr: model.ErrInvalidCredentials},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestAuthService(t)
			tokens, err := svc.Login(context.Background(), tt.email, tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			claims := &Claims{}
			_, err = jwt.ParseWithClaims(tokens.AccessToken, claims, func(*jwt.Token) (any, error) {
				return []byte(testSecret), nil
			}, jwt.WithValidMethods([]string{"HS256"}))
			if err != nil {
				t.Fatalf("parse token: %v", err)
			}
			if claims.Subject != "1" || claims.Role != "user" {
				t.Errorf("claims = %+v, want sub 1 and role user", claims)
			}
			if got := claims.ExpiresAt.Sub(claims.IssuedAt.Time); got != accessTokenTTL {
				t.Errorf("exp - iat = %v, want %v", got, accessTokenTTL)
			}
			if tokens.RefreshToken == "" {
				t.Error("refresh token is empty")
			}
		})
	}
}

func TestAuthServiceParseAccessToken(t *testing.T) {
	sign := func(method jwt.SigningMethod, key any, exp time.Time) string {
		claims := Claims{Role: "user", RegisteredClaims: jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(exp)}}
		token, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatalf("sign: %v", err)
		}
		return token
	}
	later := time.Now().Add(time.Minute)
	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{name: "valid", token: sign(jwt.SigningMethodHS256, []byte(testSecret), later), wantErr: false},
		{name: "expired", token: sign(jwt.SigningMethodHS256, []byte(testSecret), time.Now().Add(-time.Minute)), wantErr: true},
		{name: "wrong secret", token: sign(jwt.SigningMethodHS256, []byte("other-secret"), later), wantErr: true},
		{name: "wrong method", token: sign(jwt.SigningMethodHS512, []byte(testSecret), later), wantErr: true},
		{name: "malformed", token: "not-a-token", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestAuthService(t)
			userID, role, err := svc.ParseAccessToken(tt.token)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && (userID != 1 || role != "user") {
				t.Errorf("got user %d role %q, want 1 user", userID, role)
			}
		})
	}
}

func TestAuthServiceRefreshRotates(t *testing.T) {
	svc := newTestAuthService(t)
	old := login(t, svc)

	next, err := svc.Refresh(context.Background(), old.RefreshToken)
	if err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	if next.RefreshToken == old.RefreshToken {
		t.Error("refresh token was not rotated")
	}
	if _, err := svc.Refresh(context.Background(), old.RefreshToken); !errors.Is(err, model.ErrInvalidRefreshToken) {
		t.Errorf("reuse old token: err = %v, want %v", err, model.ErrInvalidRefreshToken)
	}
}

func TestAuthServiceRefreshExpired(t *testing.T) {
	svc := newTestAuthService(t)
	tokens := login(t, svc)
	stored, _ := svc.refreshTokens.GetByHash(context.Background(), hashToken(tokens.RefreshToken))
	stored.ExpiresAt = time.Now().Add(-time.Minute)

	if _, err := svc.Refresh(context.Background(), tokens.RefreshToken); !errors.Is(err, model.ErrInvalidRefreshToken) {
		t.Errorf("err = %v, want %v", err, model.ErrInvalidRefreshToken)
	}
}

func TestAuthServiceLogout(t *testing.T) {
	svc := newTestAuthService(t)
	tokens := login(t, svc)

	if err := svc.Logout(context.Background(), tokens.RefreshToken); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := svc.Refresh(context.Background(), tokens.RefreshToken); !errors.Is(err, model.ErrInvalidRefreshToken) {
		t.Errorf("refresh after logout: err = %v, want %v", err, model.ErrInvalidRefreshToken)
	}
}
