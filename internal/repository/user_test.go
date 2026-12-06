package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

func TestUserAndRefreshTokenRepositories(t *testing.T) {
	db := newTestDB(t)
	users := NewUserRepository(db)
	tokens := NewRefreshTokenRepository(db)
	ctx := context.Background()

	ann := &model.User{Email: "ann@example.com", PasswordHash: "hash"}
	if err := users.Create(ctx, ann); err != nil {
		t.Fatalf("create: %v", err)
	}
	if ann.Role != "user" {
		t.Errorf("role = %q, want default user", ann.Role)
	}
	if err := users.Create(ctx, &model.User{Email: "ann@example.com", PasswordHash: "hash"}); !errors.Is(err, model.ErrEmailTaken) {
		t.Errorf("duplicate email: err = %v, want %v", err, model.ErrEmailTaken)
	}
	if got, err := users.GetByEmail(ctx, "ann@example.com"); err != nil || got.ID != ann.ID {
		t.Errorf("GetByEmail = %v, %v", got, err)
	}
	if _, err := users.GetByEmail(ctx, "ghost@example.com"); !errors.Is(err, model.ErrUserNotFound) {
		t.Errorf("GetByEmail unknown: err = %v", err)
	}
	if got, err := users.GetByID(ctx, ann.ID); err != nil || got.Email != ann.Email {
		t.Errorf("GetByID = %v, %v", got, err)
	}
	if _, err := users.GetByID(ctx, 999); !errors.Is(err, model.ErrUserNotFound) {
		t.Errorf("GetByID unknown: err = %v", err)
	}
	if list, err := users.List(ctx); err != nil || len(list) != 1 {
		t.Errorf("List = %v, %v", list, err)
	}

	token := &model.RefreshToken{UserID: ann.ID, TokenHash: "abc123", ExpiresAt: time.Now().Add(time.Hour)}
	if err := tokens.Create(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}
	if got, err := tokens.GetByHash(ctx, "abc123"); err != nil || got.UserID != ann.ID {
		t.Errorf("GetByHash = %v, %v", got, err)
	}
	if err := tokens.DeleteByHash(ctx, "abc123"); err != nil {
		t.Errorf("DeleteByHash: %v", err)
	}
	if err := tokens.DeleteByHash(ctx, "abc123"); !errors.Is(err, model.ErrInvalidRefreshToken) {
		t.Errorf("second DeleteByHash: err = %v", err)
	}
	if _, err := tokens.GetByHash(ctx, "abc123"); !errors.Is(err, model.ErrInvalidRefreshToken) {
		t.Errorf("GetByHash after delete: err = %v", err)
	}
}
