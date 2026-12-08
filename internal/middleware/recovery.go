package middleware

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/Aakash-Gupta101/notes-api/pkg/response"
)

var internalError = response.ErrorResponse{Code: "internal_error", Message: "internal server error"}

func Recovery(log *zap.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		log.Error("panic recovered", zap.String("request_id", c.GetString(RequestIDKey)), zap.Any("panic", recovered), zap.Stack("stack"))
		c.AbortWithStatusJSON(http.StatusInternalServerError, internalError)
	})
}
