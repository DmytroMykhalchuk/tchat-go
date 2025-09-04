package info

import (
	email "tchat/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func RegisterUtilRoutes(router *gin.RouterGroup) {
	router.GET("/ping", func(ctx *gin.Context) {
		log.Info().Str("2", "fdg").Msg("egwethe")
		ctx.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	router.GET("/run-mail", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"code":    http.StatusOK,
			"status":  "Success",
			"message": "Success",
			"data":    nil,
		})
		mailer := email.InitEmail()
		err := mailer.Send(
			"dimamuchalchuk@gmail.com",
			"Привіт із Go!",
			"Це звичайний текстовий лист",
			"<h1>Привіт!</h1><p>Це HTML лист з <b>Go</b>.</p>",
		)
		if err != nil {
			log.Logger.Println("Не вдалося надіслати лист:", err)
		}
		ctx.JSON(http.StatusOK, gin.H{
			"code":    http.StatusOK,
			"status":  "Success",
			"message": "Success",
			"data":    nil,
		})
	})

	router.GET("/run", func(ctx *gin.Context) {

		ctx.JSON(http.StatusOK, gin.H{
			"code":    http.StatusOK,
			"status":  "Success",
			"message": "Success",
			"data":    nil,
		})
	})

}