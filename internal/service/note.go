package service

import (
	"context"
	"strings"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

type NoteRepository interface {
	Create(ctx context.Context, note *model.Note) error
	List(ctx context.Context, search string) ([]model.Note, error)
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

func (s *NoteService) Create(ctx context.Context, in NoteInput) (*model.Note, error) {
	note := &model.Note{Title: in.Title, Body: in.Body, Pinned: in.Pinned, Priority: priorityOrDefault(in.Priority)}
	if err := s.repo.Create(ctx, note); err != nil {
		return nil, err
	}
	return note, nil
}

func (s *NoteService) List(ctx context.Context, search string) ([]model.Note, error) {
	return s.repo.List(ctx, strings.TrimSpace(search))
}

func (s *NoteService) Get(ctx context.Context, id uint) (*model.Note, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *NoteService) Update(ctx context.Context, id uint, in NoteInput) (*model.Note, error) {
	note, err := s.repo.GetByID(ctx, id)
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

func (s *NoteService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func priorityOrDefault(p string) string {
	if p == "" {
		return "medium"
	}
	return p
}
