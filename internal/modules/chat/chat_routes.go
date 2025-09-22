package chat

import (
	"github.com/gin-gonic/gin"
)

func RegisterChatRoutes(router *gin.RouterGroup) {
	cc := ChatController{}

	router.GET("", cc.ListChats)
	router.GET("check/:userId", cc.CheckChat)
	router.GET(":id", cc.ShowChat)
	router.POST("", cc.CreateChat)
	router.POST(":id/messages", cc.SendMessage)
}
