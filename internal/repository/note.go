package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

type NoteRepository interface {
	Create(ctx context.Context, note *model.Note) error
	List(ctx context.Context, search string) ([]model.Note, error)
	GetByID(ctx context.Context, id uint) (*model.Note, error)
	Update(ctx context.Context, note *model.Note) error
	Delete(ctx context.Context, id uint) error
}

type noteRepository struct {
	db *gorm.DB
}

func NewNoteRepository(db *gorm.DB) NoteRepository {
	return &noteRepository{db: db}
}

func (r *noteRepository) Create(ctx context.Context, note *model.Note) error {
	return r.db.WithContext(ctx).Create(note).Error
}

func (r *noteRepository) List(ctx context.Context, search string) ([]model.Note, error) {
	notes := []model.Note{}
	query := r.db.WithContext(ctx).Order("created_at DESC")
	if search != "" {
		query = query.Where("title ILIKE ?", "%"+search+"%")
	}
	err := query.Find(&notes).Error
	return notes, err
}

func (r *noteRepository) GetByID(ctx context.Context, id uint) (*model.Note, error) {
	var note model.Note
	err := r.db.WithContext(ctx).First(&note, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &note, nil
}

func (r *noteRepository) Update(ctx context.Context, note *model.Note) error {
	return r.db.WithContext(ctx).Save(note).Error
}

func (r *noteRepository) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&model.Note{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}
