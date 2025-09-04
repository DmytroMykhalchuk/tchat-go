package middleware

import (
	"os"
	"strings"
	"tchat/infrastructure/initializer"
	"tchat/internal/modules/user"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequireAuth(ctx *gin.Context) {
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		ctx.AbortWithStatus(401)
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_KEY")), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		ctx.AbortWithStatus(401)
		return
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if float64(time.Now().Unix()) > claims["exp"].(float64) {
			ctx.AbortWithStatusJSON(401, gin.H{
				"message": "token_expired",
			})
			return
		}

		var user user.User
		initializer.DB.First(&user, claims["sub"])

		if user.ID == 0 {
			ctx.AbortWithStatus(401)
			return
		}
		ctx.Set("user", user)

		ctx.Next()
	} else {
		ctx.AbortWithStatus(401)
		return
	}

}
