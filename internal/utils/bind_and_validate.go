package utils

import (
	"errors"
	"fmt"
	"tchat/infrastructure/initializer"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func BindAndValidate[T any](c *gin.Context) (*T, bool) {
	var reqBody T

	if err := c.ShouldBind(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, ApiResponse{
			Code:    http.StatusBadRequest,
			Status:  "error",
			Message: "Invalid request format",
			Data:    nil,
		})
		return nil, false
	}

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
				Message: "Bad request",
				Data:    errorMessages,
			})
			return nil, false
		}

		c.JSON(http.StatusBadRequest, ApiResponse{
			Code:    http.StatusBadRequest,
			Status:  "error",
			Message: "Bad request",
			Data:    err.Error(),
		})
		return nil, false
	}

	return &reqBody, true
}
