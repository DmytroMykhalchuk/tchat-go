package main

import (
	"tchat/infrastructure/initializer"
	"tchat/internal/modules/auth"
	"tchat/internal/modules/info"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func init() {
	initializer.LoadEnvVariables()
	initializer.ConnectToDb()
	initializer.InitLogs()
	initializer.InitValidating()
}

func main() {
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	router.Static("/public", "./public")

	api := router.Group("/api")
	{
		info.RegisterUtilRoutes(api)
		auth.RegisterAuthRoutes(api)
	}

	router.Run()
}
