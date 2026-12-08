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
