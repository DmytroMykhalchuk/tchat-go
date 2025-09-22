package user

import (
	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(router *gin.RouterGroup) {
	uc := UserController{}

	router.GET("/profile/me", uc.Me)
	router.POST("/profile/update", uc.UpdateProfile)
	router.POST("/profile/delete", uc.DeleteProfile)
	router.GET("/profile/search", uc.SearchProfile)

}
