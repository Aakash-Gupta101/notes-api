package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Aakash-Gupta101/notes-api/pkg/response"
)

const (
	UserIDKey = "user_id"
	RoleKey   = "role"
)

type TokenParser interface {
	ParseAccessToken(token string) (uint, string, error)
}

func AuthRequired(parser TokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || token == "" {
			abortWith(c, http.StatusUnauthorized, "unauthorized", "missing or malformed token")
			return
		}
		userID, role, err := parser.ParseAccessToken(token)
		if err != nil {
			abortWith(c, http.StatusUnauthorized, "unauthorized", "invalid or expired token")
			return
		}
		c.Set(UserIDKey, userID)
		c.Set(RoleKey, role)
		c.Next()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString(RoleKey) != role {
			abortWith(c, http.StatusForbidden, "forbidden", role+" role required")
			return
		}
		c.Next()
	}
}

func abortWith(c *gin.Context, status int, code, message string) {
	c.Error(&response.AppError{Status: status, Code: code, Message: message})
	c.Abort()
}
