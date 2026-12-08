package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/Aakash-Gupta101/notes-api/internal/model"
	"github.com/Aakash-Gupta101/notes-api/pkg/response"
)

func ErrorHandler(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err

		var appErr *response.AppError
		var validationErr *model.ValidationError
		switch {
		case errors.As(err, &appErr):
			c.JSON(appErr.Status, response.ErrorResponse{Code: appErr.Code, Message: appErr.Message, Details: appErr.Details})
		case errors.As(err, &validationErr):
			c.JSON(http.StatusBadRequest, response.ErrorResponse{Code: "validation_error", Message: "invalid input", Details: map[string]string{validationErr.Field: validationErr.Message}})
		case errors.Is(err, model.ErrNotFound), errors.Is(err, model.ErrUserNotFound):
			c.JSON(http.StatusNotFound, response.ErrorResponse{Code: "not_found", Message: err.Error()})
		case errors.Is(err, model.ErrEmailTaken):
			c.JSON(http.StatusConflict, response.ErrorResponse{Code: "email_taken", Message: err.Error()})
		case errors.Is(err, model.ErrForbidden):
			c.JSON(http.StatusForbidden, response.ErrorResponse{Code: "forbidden", Message: err.Error()})
		case errors.Is(err, model.ErrInvalidRefreshToken):
			c.JSON(http.StatusUnauthorized, response.ErrorResponse{Code: "invalid_refresh_token", Message: err.Error()})
		case errors.Is(err, model.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, response.ErrorResponse{Code: "invalid_credentials", Message: err.Error()})
		default:
			log.Error("internal error", zap.String("request_id", c.GetString(RequestIDKey)), zap.Error(err))
			c.JSON(http.StatusInternalServerError, internalError)
		}
	}
}
