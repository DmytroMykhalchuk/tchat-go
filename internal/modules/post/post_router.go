package post

import (
	"github.com/gin-gonic/gin"
)

func RegisterPostRoutes(router *gin.Engine) {
	pc := PostController{}

	router.POST("/posts", pc.Create)
	router.GET("/posts", pc.Index)
	router.GET("/posts/:id", pc.Show)
	router.POST("/posts/:id", pc.Update)
	router.DELETE("/posts/:id", pc.Delete)
}
