package service

import (
	"context"
	"strings"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

type NoteRepository interface {
	Create(ctx context.Context, note *model.Note) error
	List(ctx context.Context, userID uint, search, sort string) ([]model.Note, error)
	GetByID(ctx context.Context, id uint) (*model.Note, error)
	Update(ctx context.Context, note *model.Note) error
	Delete(ctx context.Context, id uint) error
}

type NoteInput struct {
	Title    string
	Body     string
	Pinned   bool
	Priority string
}

type NoteService struct {
	repo NoteRepository
}

func NewNoteService(repo NoteRepository) *NoteService {
	return &NoteService{repo: repo}
}

func (s *NoteService) Create(ctx context.Context, userID uint, in NoteInput) (*model.Note, error) {
	if err := validateNote(in); err != nil {
		return nil, err
	}
	note := &model.Note{UserID: userID, Title: in.Title, Body: in.Body, Pinned: in.Pinned, Priority: priorityOrDefault(in.Priority)}
	if err := s.repo.Create(ctx, note); err != nil {
		return nil, err
	}
	return note, nil
}

func (s *NoteService) List(ctx context.Context, userID uint, search, sort string) ([]model.Note, error) {
	return s.repo.List(ctx, userID, strings.TrimSpace(search), sort)
}

func (s *NoteService) Get(ctx context.Context, userID, id uint) (*model.Note, error) {
	note, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if note.UserID != userID {
		return nil, model.ErrForbidden
	}
	return note, nil
}

func (s *NoteService) Update(ctx context.Context, userID, id uint, in NoteInput) (*model.Note, error) {
	if err := validateNote(in); err != nil {
		return nil, err
	}
	note, err := s.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	note.Title = in.Title
	note.Body = in.Body
	note.Pinned = in.Pinned
	note.Priority = priorityOrDefault(in.Priority)
	if err := s.repo.Update(ctx, note); err != nil {
		return nil, err
	}
	return note, nil
}

func (s *NoteService) Delete(ctx context.Context, userID uint, role string, id uint) error {
	note, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if note.UserID != userID && role != "admin" {
		return model.ErrForbidden
	}
	return s.repo.Delete(ctx, id)
}

func validateNote(in NoteInput) error {
	if len(strings.TrimSpace(in.Title)) < 2 {
		return &model.ValidationError{Field: "title", Message: "must have at least 2 non-space characters"}
	}
	switch in.Priority {
	case "", "low", "medium", "high":
		return nil
	}
	return &model.ValidationError{Field: "priority", Message: "must be one of: low medium high"}
}

func priorityOrDefault(p string) string {
	if p == "" {
		return "medium"
	}
	return p
}
