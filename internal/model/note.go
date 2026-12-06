package model

import (
	"errors"
	"time"
)

var (
	ErrNotFound  = errors.New("note not found")
	ErrForbidden = errors.New("you do not have access to this note")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + " " + e.Message
}

type Note struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Title     string    `gorm:"size:200;not null" json:"title"`
	Body      string    `gorm:"type:text" json:"body"`
	Pinned    bool      `json:"pinned"`
	Priority  string    `gorm:"size:10;not null;default:medium" json:"priority"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
