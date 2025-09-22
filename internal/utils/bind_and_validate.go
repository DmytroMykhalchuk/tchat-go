package utils

import (
	"errors"
	"fmt"
	"net/http"
	"tchat/infrastructure/initializer"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// for JSON
func BindAndValidateJSON[T any](c *gin.Context) (*T, bool)  {
	var reqBody T

	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, ApiResponse{
			Code:    http.StatusBadRequest,
			Status:  "error",
			Message: "Invalid JSON format",
			Data:    nil,
		})
		c.Abort()
		return nil, false
	}

	if !validateStruct(c, reqBody) {
		return nil, false
	}

	return &reqBody, true
}

// for Form
func BindAndValidateForm[T any](c *gin.Context) (*T, bool)  {
	var reqBody T

	if err := c.ShouldBind(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, ApiResponse{
			Code:    http.StatusBadRequest,
			Status:  "error",
			Message: "Invalid form format",
			Data:    nil,
		})
		c.Abort()
		return nil, false
	}

	if !validateStruct(c, reqBody) {
		return nil, false
	}

	return &reqBody, true
}

// for Multipart Form
func BindAndValidateMultipart[T any](c *gin.Context) (*T, bool) {
	var reqBody T

	if err := c.ShouldBindWith(&reqBody, binding.FormMultipart); err != nil {
		c.JSON(http.StatusBadRequest, ApiResponse{
			Code:    http.StatusBadRequest,
			Status:  "error",
			Message: "Invalid multipart form format",
			Data:    nil,
		})
		c.Abort()
		return nil, false
	}

	if !validateStruct(c, reqBody) {
		return nil, false
	}

	return &reqBody, true
}

func validateStruct[T any](c *gin.Context, reqBody T) bool {
	if err := initializer.Validate.Struct(reqBody); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			errorMessages := make([]string, len(ve))
			for i, fe := range ve {
				errorMessages[i] = fmt.Sprintf("Field '%s' failed on the '%s' tag", fe.Field(), fe.Tag())
			}

			c.JSON(http.StatusBadRequest, ApiResponse{
				Code:    http.StatusBadRequest,
				Status:  "error",
				Message: "Validation failed",
				Data:    errorMessages,
			})
			c.Abort()
			return false
		}

		c.JSON(http.StatusBadRequest, ApiResponse{
			Code:    http.StatusBadRequest,
			Status:  "error",
			Message: "Validation error",
			Data:    err.Error(),
		})
		c.Abort()
		return false
	}
	return true
}

func BindAndValidateAuto[T any](c *gin.Context) (*T, bool) {
	contentType := c.GetHeader("Content-Type")
	
	switch {
	case contentType == "application/json":
		return BindAndValidateJSON[T](c)
	case contentType == "application/x-www-form-urlencoded":
		return BindAndValidateForm[T](c)
	case contentType == "" && c.Request.Method == "GET":
		return BindAndValidateForm[T](c) // Query parameters
	case containsMultipart(contentType):
		return BindAndValidateMultipart[T](c)
	default:
		return BindAndValidateJSON[T](c)
	}
}

func containsMultipart(contentType string) bool {
	return len(contentType) > 19 && contentType[:19] == "multipart/form-data"
}