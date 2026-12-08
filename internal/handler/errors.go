package handler

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"github.com/Aakash-Gupta101/notes-api/pkg/response"
)

func bindError(err error) *response.AppError {
	return &response.AppError{
		Status:  http.StatusBadRequest,
		Code:    "validation_error",
		Message: "invalid input",
		Details: response.ValidationDetails(err),
	}
}

func RouteNotFound(c *gin.Context) {
	c.Error(&response.AppError{Status: http.StatusNotFound, Code: "not_found", Message: "route not found"})
}

func useJSONFieldNames() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		if name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]; name != "" {
			return name
		}
		return f.Tag.Get("form")
	})
}
