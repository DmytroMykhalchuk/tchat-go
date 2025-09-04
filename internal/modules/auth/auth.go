package auth

import (
	"tchat/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterAuthRoutes(router *gin.RouterGroup) {
	pc := AuthController{}

	router.POST("/auth/login", pc.Login)
	router.GET("/auth/me", middleware.RequireAuth, pc.Me)
	router.POST("/auth/refresh", pc.RefreshToken)
	router.POST("/auth/resend-code", pc.ResendEmailCode)
	router.POST("/auth/confirm-code", pc.ConfirmEmailCode)
	router.POST("/auth/logout", middleware.RequireAuth, pc.Logout)
	router.POST("/auth/google", pc.GoogleAuth)

}
