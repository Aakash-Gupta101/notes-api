package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Aakash-Gupta101/notes-api/pkg/response"
)

var internalError = response.ErrorResponse{Code: "internal_error", Message: "internal server error"}

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		log.Printf("panic recovered: %v", recovered)
		c.AbortWithStatusJSON(http.StatusInternalServerError, internalError)
	})
}
