package response

import (
	"errors"
	"maps"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestValidationDetails(t *testing.T) {
	type input struct {
		Title    string `validate:"required"`
		Short    string `validate:"min=2"`
		Long     string `validate:"max=3"`
		Email    string `validate:"email"`
		Priority string `validate:"oneof=low high"`
		Number   string `validate:"numeric"`
	}
	err := validator.New().Struct(input{Short: "a", Long: "abcd", Email: "x", Priority: "mid", Number: "x"})

	want := map[string]string{
		"Title":    "is required",
		"Short":    "must be at least 2 characters",
		"Long":     "must be at most 3 characters",
		"Email":    "must be a valid email",
		"Priority": "must be one of: low high",
		"Number":   "is invalid",
	}
	if got := ValidationDetails(err); !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestValidationDetailsOtherError(t *testing.T) {
	if got := ValidationDetails(errors.New("unexpected EOF")); got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

func TestAppErrorMessage(t *testing.T) {
	if got := (&AppError{Message: "invalid note id"}).Error(); got != "invalid note id" {
		t.Errorf("Error() = %q", got)
	}
}
