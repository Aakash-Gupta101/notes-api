package service

import (
	"context"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

type fakeUserRepo struct {
	users  map[string]*model.User
	nextID uint
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: map[string]*model.User{}, nextID: 1}
}

func (r *fakeUserRepo) Create(ctx context.Context, user *model.User) error {
	if _, ok := r.users[user.Email]; ok {
		return model.ErrEmailTaken
	}
	user.ID = r.nextID
	r.nextID++
	r.users[user.Email] = user
	return nil
}

func (r *fakeUserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	user, ok := r.users[email]
	if !ok {
		return nil, model.ErrUserNotFound
	}
	return user, nil
}

func (r *fakeUserRepo) GetByID(ctx context.Context, id uint) (*model.User, error) {
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, model.ErrUserNotFound
}

func (r *fakeUserRepo) List(ctx context.Context) ([]model.User, error) {
	users := []model.User{}
	for _, user := range r.users {
		users = append(users, *user)
	}
	return users, nil
}

type fakeRefreshTokenRepo struct {
	tokens map[string]*model.RefreshToken
}

func newFakeRefreshTokenRepo() *fakeRefreshTokenRepo {
	return &fakeRefreshTokenRepo{tokens: map[string]*model.RefreshToken{}}
}

func (r *fakeRefreshTokenRepo) Create(ctx context.Context, token *model.RefreshToken) error {
	r.tokens[token.TokenHash] = token
	return nil
}

func (r *fakeRefreshTokenRepo) GetByHash(ctx context.Context, hash string) (*model.RefreshToken, error) {
	token, ok := r.tokens[hash]
	if !ok {
		return nil, model.ErrInvalidRefreshToken
	}
	return token, nil
}

func (r *fakeRefreshTokenRepo) DeleteByHash(ctx context.Context, hash string) error {
	if _, ok := r.tokens[hash]; !ok {
		return model.ErrInvalidRefreshToken
	}
	delete(r.tokens, hash)
	return nil
}
