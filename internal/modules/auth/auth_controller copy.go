package auth

// import (
// 	"net/http"
// 	"os"
// 	"tchat/infrastructure/initializer"
// 	"tchat/internal/modules/user"
// 	"tchat/internal/utils"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"github.com/golang-jwt/jwt/v5"
// 	"golang.org/x/crypto/bcrypt"
// )

// type AuthController struct {
// 	Controller *utils.BaseController
// }

// func (ac *AuthController) Register(ctx *gin.Context) {
// 	reqBody, ok := utils.BindAndValidate[RegisterUserRequest](ctx)
// 	if !ok {
// 		return
// 	}

// 	hash, err := bcrypt.GenerateFromPassword([]byte(reqBody.Password), 10)
// 	if err != nil {
// 		ctx.JSON(http.StatusBadRequest, gin.H{})
// 		return
// 	}
// 	user := user.User{Email: reqBody.Email, Password: string(hash)}
// 	result := initializer.DB.Create(&user)

// 	if result.Error != nil {
// 		ctx.JSON(http.StatusBadRequest, utils.DefaultDbFailed)
// 		return
// 	}

// 	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
// 		Code:    http.StatusAccepted,
// 		Status:  "success",
// 		Message: "Created",
// 		Data:    user,
// 	})
// }

// func (ac *AuthController) Login(ctx *gin.Context) {
// 	reqBody, ok := utils.BindAndValidate[LoginUserRequest](ctx)

// 	if !ok {
// 		return
// 	}

// 	var user user.User

// 	initializer.DB.First(&user, "email = ?", reqBody.Email)

// 	if user.ID == 0 {
// 		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
// 			Code: 403,
// 		})
// 		return
// 	}

// 	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(reqBody.Password))
// 	if err != nil {
// 		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
// 			Code: 403,
// 		})
// 		return
// 	}

// 	tokenString, err := utils.GenerateToken(user.ID)

// 	if err != nil {
// 		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
// 			Code: 400,
// 		})
// 		return
// 	}

// 	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
// 		Code: http.StatusOK,
// 		Data: gin.H{"token": tokenString},
// 	})
// }

// func (ac *AuthController) Me(ctx *gin.Context) {
// 	user, _ := ctx.Get("user")

// 	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
// 		Code:    http.StatusOK,
// 		Status:  "success",
// 		Message: "Success",
// 		Data:    user,
// 	})
// }

// func (ac *AuthController) RefreshToken(ctx *gin.Context) {
// 	refreshTokenString, err := ctx.Cookie("refresh_token")
// 	if err != nil {
// 		ctx.AbortWithStatusJSON(401, gin.H{"error": "refresh token missing"})
// 		return
// 	}

// 	token, err := jwt.Parse(refreshTokenString, func(token *jwt.Token) (interface{}, error) {
// 		return []byte(os.Getenv("JWT_REFRESH_KEY")), nil
// 	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

// 	if err != nil || !token.Valid {
// 		ctx.AbortWithStatusJSON(401, gin.H{"error": "invalid refresh token"})
// 		return
// 	}

// 	claims, ok := token.Claims.(jwt.MapClaims)
// 	if !ok || claims["sub"] == nil {
// 		ctx.AbortWithStatusJSON(401, gin.H{"error": "invalid claims"})
// 		return
// 	}

// 	exp := int64(claims["exp"].(float64))
// 	if time.Now().Unix() > exp {
// 		ctx.AbortWithStatusJSON(401, gin.H{"error": "refresh token expired"})
// 		return
// 	}

// 	userID := uint(claims["sub"].(float64))

// 	var user user.User
// 	if err := initializer.DB.First(&user, userID).Error; err != nil {
// 		ctx.AbortWithStatusJSON(401, gin.H{"error": "user not found"})
// 		return
// 	}

// 	newAccessToken, err := utils.GenerateToken(userID)
// 	if err != nil {
// 		ctx.AbortWithStatusJSON(500, gin.H{"error": "could not create token"})
// 		return
// 	}

// 	ctx.JSON(200, gin.H{
// 		"access_token": newAccessToken,
// 	})
// }
//


// todo for admin