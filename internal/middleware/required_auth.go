package middleware

import (
	"errors"
	"net/http"
	"os"
	"strconv"
	"tchat/infrastructure/initializer"
	"tchat/internal/modules/user"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte(os.Getenv("JWT_KEY"))

func RequireAuth(ctx *gin.Context) {
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" || len(authHeader) < 8 || authHeader[:7] != "Bearer " {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	tokenString := authHeader[7:]

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("invalid algorithm")
		}
		return secretKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil || !token.Valid {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	exp, ok := claims["exp"].(float64)
	if !ok || time.Now().Unix() > int64(exp) {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "token_expired"})
		return
	}

	subValue := claims["sub"]
	if subValue == nil {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var userID uint64

	switch v := subValue.(type) {
	case float64:
		userID = uint64(v)
	case string:
		id, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		userID = id
	default:
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var u user.User
	initializer.DB.First(&u, userID)

	if u.ID == 0 {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	ctx.Set("user", u)
	ctx.Next()
}


// todo check ip address and user agent for additional security