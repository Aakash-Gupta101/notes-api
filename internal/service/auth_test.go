package service

import (
	"context"
	"errors"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

const testSecret = "test-secret"

func newTestAuthService(t *testing.T) *AuthService {
	t.Helper()
	svc := NewAuthService(newFakeUserRepo(), testSecret)
	svc.cost = bcrypt.MinCost
	if _, err := svc.Register(context.Background(), "ann@example.com", "password123"); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return svc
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
			token, err := svc.Login(context.Background(), tt.email, tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			claims := &Claims{}
			_, err = jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) {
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
		})
	}
}

func TestNewAuthServiceUsesCost12(t *testing.T) {
	if got := NewAuthService(newFakeUserRepo(), testSecret).cost; got != 12 {
		t.Errorf("cost = %d, want 12", got)
	}
}
