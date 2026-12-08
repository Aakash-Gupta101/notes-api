package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

const (
	ann   uint = 1
	bob   uint = 2
	admin uint = 3
)

func newTestNoteService() (*NoteService, *fakeNoteRepo) {
	repo := newFakeNoteRepo(model.Note{UserID: ann, Title: "Ann's note", Priority: "low"})
	return NewNoteService(repo), repo
}

func TestNoteServiceCreate(t *testing.T) {
	tests := []struct {
		name         string
		in           NoteInput
		wantErr      bool
		wantField    string
		wantPriority string
	}{
		{name: "valid", in: NoteInput{Title: "Learn Go", Priority: "high"}, wantPriority: "high"},
		{name: "empty priority becomes medium", in: NoteInput{Title: "Learn Go"}, wantPriority: "medium"},
		{name: "blank title", in: NoteInput{Title: "    "}, wantErr: true, wantField: "title"},
		{name: "one letter after trim", in: NoteInput{Title: " a "}, wantErr: true, wantField: "title"},
		{name: "unknown priority", in: NoteInput{Title: "Learn Go", Priority: "urgent"}, wantErr: true, wantField: "priority"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newTestNoteService()
			note, err := svc.Create(context.Background(), bob, tt.in)
			if tt.wantErr {
				var verr *model.ValidationError
				if !errors.As(err, &verr) || verr.Field != tt.wantField {
					t.Fatalf("err = %v, want validation error on %s", err, tt.wantField)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if note.UserID != bob || note.Priority != tt.wantPriority {
				t.Errorf("got user %d priority %q, want user %d priority %q", note.UserID, note.Priority, bob, tt.wantPriority)
			}
		})
	}
}

func TestNoteServiceGet(t *testing.T) {
	tests := []struct {
		name    string
		userID  uint
		id      uint
		wantErr error
	}{
		{name: "owner", userID: ann, id: 1, wantErr: nil},
		{name: "other user", userID: bob, id: 1, wantErr: model.ErrForbidden},
		{name: "unknown id", userID: ann, id: 99, wantErr: model.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newTestNoteService()
			if _, err := svc.Get(context.Background(), tt.userID, tt.id); !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestNoteServiceUpdate(t *testing.T) {
	tests := []struct {
		name    string
		userID  uint
		id      uint
		in      NoteInput
		wantErr error
	}{
		{name: "owner", userID: ann, id: 1, in: NoteInput{Title: "Updated"}, wantErr: nil},
		{name: "other user", userID: bob, id: 1, in: NoteInput{Title: "Hacked"}, wantErr: model.ErrForbidden},
		{name: "admin is not owner", userID: admin, id: 1, in: NoteInput{Title: "Hacked"}, wantErr: model.ErrForbidden},
		{name: "unknown id", userID: ann, id: 99, in: NoteInput{Title: "Updated"}, wantErr: model.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newTestNoteService()
			_, err := svc.Update(context.Background(), tt.userID, tt.id, tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && repo.notes[1].Title != "Updated" {
				t.Errorf("title = %q, want Updated", repo.notes[1].Title)
			}
			if tt.wantErr != nil && tt.id == 1 && repo.notes[1].Title != "Ann's note" {
				t.Errorf("note changed to %q on a failed update", repo.notes[1].Title)
			}
		})
	}
}

func TestNoteServiceUpdateValidation(t *testing.T) {
	svc, _ := newTestNoteService()
	var verr *model.ValidationError
	if _, err := svc.Update(context.Background(), ann, 1, NoteInput{Title: "  "}); !errors.As(err, &verr) {
		t.Fatalf("err = %v, want a validation error", err)
	}
}

func TestNoteServiceDelete(t *testing.T) {
	tests := []struct {
		name    string
		userID  uint
		role    string
		id      uint
		wantErr error
	}{
		{name: "owner", userID: ann, role: "user", id: 1, wantErr: nil},
		{name: "other user", userID: bob, role: "user", id: 1, wantErr: model.ErrForbidden},
		{name: "admin deletes any note", userID: admin, role: "admin", id: 1, wantErr: nil},
		{name: "unknown id", userID: ann, role: "user", id: 99, wantErr: model.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newTestNoteService()
			err := svc.Delete(context.Background(), tt.userID, tt.role, tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			_, stillThere := repo.notes[1]
			if wantThere := tt.wantErr != nil; tt.id == 1 && stillThere != wantThere {
				t.Errorf("note still there = %v, want %v", stillThere, wantThere)
			}
		})
	}
}

func TestNoteServiceListOnlyOwnNotes(t *testing.T) {
	svc, _ := newTestNoteService()
	if _, err := svc.Create(context.Background(), bob, NoteInput{Title: "Bob's note"}); err != nil {
		t.Fatal(err)
	}
	notes, err := svc.List(context.Background(), bob, "  ", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].UserID != bob {
		t.Errorf("bob sees %+v, want only his own note", notes)
	}
}

func TestUserService(t *testing.T) {
	repo := newFakeUserRepo()
	_ = repo.Create(context.Background(), &model.User{Email: "ann@example.com", Role: "user"})
	svc := NewUserService(repo)

	if user, err := svc.Get(context.Background(), 1); err != nil || user.Email != "ann@example.com" {
		t.Errorf("Get(1) = %v, %v", user, err)
	}
	if _, err := svc.Get(context.Background(), 99); !errors.Is(err, model.ErrUserNotFound) {
		t.Errorf("Get(99) err = %v, want %v", err, model.ErrUserNotFound)
	}
	if users, err := svc.List(context.Background()); err != nil || len(users) != 1 {
		t.Errorf("List = %v, %v", users, err)
	}
}
