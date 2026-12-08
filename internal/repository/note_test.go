package repository

import (
	"context"
	"errors"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Note{}, &model.RefreshToken{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	clean := func() {
		db.Exec("TRUNCATE notes, users, refresh_tokens RESTART IDENTITY")
	}
	clean()
	t.Cleanup(clean)
	return db
}

func TestNoteRepositoryListSearchInjection(t *testing.T) {
	db := newTestDB(t)
	repo := NewNoteRepository(db)
	ctx := context.Background()

	injection := "' OR '1'='1"
	notes := []model.Note{
		{UserID: 1, Title: "Go basics"},
		{UserID: 1, Title: "Note about " + injection},
		{UserID: 2, Title: "Other user " + injection},
	}
	for i := range notes {
		if err := repo.Create(ctx, &notes[i]); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	got, err := repo.List(ctx, 1, injection, "")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 1 || got[0].ID != notes[1].ID {
		t.Fatalf("got %+v, want only note %d", got, notes[1].ID)
	}

	var count int64
	db.Model(&model.Note{}).Count(&count)
	if count != 3 {
		t.Errorf("notes table has %d rows, want 3", count)
	}
}

func TestNoteRepositoryListSort(t *testing.T) {
	db := newTestDB(t)
	repo := NewNoteRepository(db)
	ctx := context.Background()

	for _, title := range []string{"banana", "apple", "cherry"} {
		if err := repo.Create(ctx, &model.Note{UserID: 1, Title: title}); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	tests := []struct {
		sort string
		want []string
	}{
		{sort: "", want: []string{"cherry", "apple", "banana"}},
		{sort: "newest", want: []string{"cherry", "apple", "banana"}},
		{sort: "oldest", want: []string{"banana", "apple", "cherry"}},
		{sort: "title", want: []string{"apple", "banana", "cherry"}},
		{sort: "title; DROP TABLE notes", want: []string{"cherry", "apple", "banana"}},
	}
	for _, tt := range tests {
		t.Run(tt.sort, func(t *testing.T) {
			got, err := repo.List(ctx, 1, "", tt.sort)
			if err != nil {
				t.Fatalf("list: %v", err)
			}
			for i, note := range got {
				if note.Title != tt.want[i] {
					t.Fatalf("order = %v, want %v", titles(got), tt.want)
				}
			}
		})
	}
}

func titles(notes []model.Note) []string {
	out := make([]string, len(notes))
	for i, n := range notes {
		out[i] = n.Title
	}
	return out
}

func TestNoteRepositoryCRUD(t *testing.T) {
	db := newTestDB(t)
	repo := NewNoteRepository(db)
	ctx := context.Background()

	note := &model.Note{UserID: 1, Title: "Learn Go", Priority: "high"}
	if err := repo.Create(ctx, note); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.GetByID(ctx, note.ID)
	if err != nil || got.Title != "Learn Go" {
		t.Fatalf("GetByID = %v, %v", got, err)
	}
	got.Title = "Learn Go well"
	if err := repo.Update(ctx, got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if again, _ := repo.GetByID(ctx, note.ID); again.Title != "Learn Go well" {
		t.Errorf("title after update = %q", again.Title)
	}
	if err := repo.Delete(ctx, note.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.GetByID(ctx, note.ID); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("GetByID after delete: err = %v", err)
	}
	if err := repo.Delete(ctx, note.ID); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("second delete: err = %v", err)
	}
}
