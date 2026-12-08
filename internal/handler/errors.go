package handler

import (
	"errors"
	"log"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
)

type errorResponse struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

func respondError(c *gin.Context, status int, code, message string, details map[string]string) {
	c.AbortWithStatusJSON(status, errorResponse{Code: code, Message: message, Details: details})
}

func respondBindError(c *gin.Context, err error) {
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		respondError(c, http.StatusBadRequest, "validation_error", "invalid input", nil)
		return
	}
	details := make(map[string]string, len(verrs))
	for _, fe := range verrs {
		details[fe.Field()] = fieldMessage(fe)
	}
	respondError(c, http.StatusBadRequest, "validation_error", "invalid input", details)
}

func respondServiceError(c *gin.Context, err error) {
	if errors.Is(err, model.ErrNotFound) {
		respondError(c, http.StatusNotFound, "not_found", "note not found", nil)
		return
	}
	log.Printf("internal error: %v", err)
	respondError(c, http.StatusInternalServerError, "internal_error", "internal server error", nil)
}

func RouteNotFound(c *gin.Context) {
	respondError(c, http.StatusNotFound, "not_found", "route not found", nil)
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "min":
		return "must be at least " + fe.Param() + " characters"
	case "max":
		return "must be at most " + fe.Param() + " characters"
	default:
		return "is invalid"
	}
}

func useJSONFieldNames() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		return strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
	})
}
