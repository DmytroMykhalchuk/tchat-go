package utils

import (
	"github.com/gin-gonic/gin"
)

type BaseController struct {
}

func (bc *BaseController) FormatResponse(ctx *gin.Context, responseData *ApiResponse) {
	ctx.JSON(responseData.Code, ApiResponse{
		Code:    responseData.Code,
		Status:  responseData.Status,
		Message: responseData.Message,
		Data:    responseData.Data,
	})
	ctx.Abort();
}
