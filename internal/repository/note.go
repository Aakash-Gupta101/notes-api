package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

var sortOrders = map[string]string{
	"newest": "created_at DESC",
	"oldest": "created_at ASC",
	"title":  "title ASC",
}

type NoteRepository struct {
	db *gorm.DB
}

func NewNoteRepository(db *gorm.DB) *NoteRepository {
	return &NoteRepository{db: db}
}

func (r *NoteRepository) Create(ctx context.Context, note *model.Note) error {
	return r.db.WithContext(ctx).Create(note).Error
}

func (r *NoteRepository) List(ctx context.Context, userID uint, search, sort string) ([]model.Note, error) {
	order, ok := sortOrders[sort]
	if !ok {
		order = sortOrders["newest"]
	}
	notes := []model.Note{}
	query := r.db.WithContext(ctx).Where("user_id = ?", userID).Order(order)
	if search != "" {
		query = query.Where("title ILIKE ?", "%"+search+"%")
	}
	err := query.Find(&notes).Error
	return notes, err
}

func (r *NoteRepository) GetByID(ctx context.Context, id uint) (*model.Note, error) {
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

func (r *NoteRepository) Update(ctx context.Context, note *model.Note) error {
	return r.db.WithContext(ctx).Save(note).Error
}

func (r *NoteRepository) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&model.Note{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return model.ErrNotFound
	}
	return nil
}
