package auth

import (
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"tchat/infrastructure/initializer"
	"tchat/internal/modules/user"
	"tchat/internal/utils"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthController struct {
	Controller *utils.BaseController
}

func (ac *AuthController) Login(ctx *gin.Context) {
	reqBody, ok := utils.BindAndValidate[LoginUserRequest](ctx)

	if !ok {
		return
	}

	var findUser user.User

	initializer.DB.First(&findUser, "email = ?", reqBody.Email)

	if findUser.ID == 0 {
		findUser = user.User{Email: reqBody.Email}

		if result := initializer.DB.Create(&findUser); result.Error != nil {
			ac.Controller.FormatResponse(ctx, &utils.DefaultDbFailed)
			return
		}
	}
	if findUser.LoginCode != nil && *findUser.LoginCode != "" &&
		findUser.LoginCodeSendAt != nil && !findUser.LoginCodeSendAt.IsZero() &&
		time.Since(*findUser.LoginCodeSendAt) <= time.Minute {
		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    429,
			Status:  "error",
			Message: "Too many request, try again after 1 minute",
			// Data:    nil,
		})
		return
	}
	codeNumber := rand.IntN(99999) + 10000
	code := strconv.Itoa(codeNumber)

	findUser.LoginCode = &code
	findUser.LoginCodeSendAt = utils.TimePtr(time.Now())

	initializer.DB.Save(&findUser)

	err := SendLoginCodeMail(code, findUser.Email)
	if err != nil {
		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    500,
			Status:  "error",
			Message: "Something went wrong. Try again later",
		})
		// todo make logs
		// todo make queue
	}

	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    200,
		Status:  "success",
		Message: "Code sended",
	})
}

func (ac *AuthController) Me(ctx *gin.Context) {
	user, _ := ctx.Get("user")

	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "Success",
		Data:    user,
	})
}

func (ac *AuthController) RefreshToken(ctx *gin.Context) {
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		ctx.AbortWithStatus(401)
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithoutClaimsValidation(),
	)

	token, err := parser.ParseWithClaims(tokenString, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_KEY")), nil
	})
	if err != nil || !token.Valid {
		ctx.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || claims["sub"] == nil {
		ctx.AbortWithStatusJSON(401, gin.H{"error": "invalid claims"})
		return
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		ctx.AbortWithStatusJSON(401, gin.H{"error": "invalid exp claim"})
		return
	}

	sub, ok := claims["sub"].(float64)
	if !ok {
		ctx.AbortWithStatusJSON(401, gin.H{"error": "invalid sub claim"})
		return
	}

	if time.Now().Unix() > int64(exp) {
		// ctx.AbortWithStatusJSON(401, gin.H{"error": "token expired"})
		// return
	}

	userID := uint(sub)

	var user user.User
	if err := initializer.DB.First(&user, userID).Error; err != nil {
		ctx.AbortWithStatusJSON(401, gin.H{"error": "user not found"})
		return
	}

	newAccessToken, err := utils.GenerateToken(userID)
	if err != nil {
		ctx.AbortWithStatusJSON(500, gin.H{"error": "could not create token"})
		return
	}

	ctx.JSON(200, gin.H{
		"code":    200,
		"status":  "success",
		"message": "Successfully refreshed",
		"data": gin.H{
			"token": newAccessToken,
		},
	})
}

func (ac *AuthController) ResendEmailCode(ctx *gin.Context) {
	reqBody, ok := utils.BindAndValidate[LoginUserRequest](ctx)

	if !ok {
		return
	}

	var findUser user.User

	initializer.DB.First(&findUser, "email = ?", reqBody.Email)

	if findUser.ID == 0 {
		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    403,
			Message: "Forbidden",
			Status:  "error",
			Data:    nil,
		})
		return
	} else if findUser.LoginCode != nil && findUser.LoginCodeSendAt != nil && *findUser.LoginCode != "" && !findUser.LoginCodeSendAt.IsZero() &&
		time.Since(*findUser.LoginCodeSendAt) <= time.Minute {
		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    429,
			Status:  "error",
			Message: "Too many request, try again after 1 minute",
			Data:    nil,
		})
		return
	}
	codeNumber := rand.IntN(99999) + 10000
	code := strconv.Itoa(codeNumber)

	findUser.LoginCode = &code
	findUser.LoginCodeSendAt = utils.TimePtr(time.Now())

	initializer.DB.Save(&findUser)

	err := SendLoginCodeMail(code, findUser.Email)
	if err != nil {
		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    500,
			Status:  "error",
			Message: "Something went wrong. Try again later",
		})
		// todo make logs
		// todo make queue
	}

	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    200,
		Status:  "success",
		Message: "Code sended",
	})
}

func (ac *AuthController) ConfirmEmailCode(ctx *gin.Context) {
	reqBody, ok := utils.BindAndValidate[ConfirmEmailCode](ctx)

	if !ok {
		return
	}

	var findUser user.User

	initializer.DB.First(&findUser, "email = ?", reqBody.Email)

	if findUser.ID == 0 || findUser.LoginCode == nil || findUser.LoginCodeSendAt == nil {
		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    403,
			Message: "Forbidden",
			Status:  "error",
			Data:    nil,
		})
		return
	}

	if *findUser.LoginCode != "" && !findUser.LoginCodeSendAt.IsZero() &&
		time.Since(*findUser.LoginCodeSendAt) > time.Minute*30 {
		findUser.LoginCode = nil
		findUser.LoginCodeSendAt = nil
		initializer.DB.Save(&findUser)

		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    429,
			Status:  "error",
			Message: "Code expired. Try again",
			Data:    nil,
		})
		return
	}

	if *findUser.LoginCode != reqBody.Code {
		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    422,
			Status:  "error",
			Message: "Wrong code",
			Data: gin.H{
				"null": findUser.LoginCode == nil,
				"code": *findUser.LoginCode != reqBody.Code,
			},
		})

		return
	}
	findUser.LoginCode = nil
	findUser.LoginCodeSendAt = nil
	initializer.DB.Save(&findUser)

	ac.sendGeneratedToken(ctx, findUser)
}

func (ac *AuthController) Logout(ctx *gin.Context) {
	user, _ := ctx.Get("user")

	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "Success",
		Data:    user,
	})
}

func (ac *AuthController) GoogleAuth(ctx *gin.Context) {
	reqBody, ok := utils.BindAndValidate[GoogleAuthRequest](ctx)

	if !ok {
		return
	}

	resp, err := http.PostForm("https://oauth2.googleapis.com/token", url.Values{
		"code":          {reqBody.AuthCode},
		"client_id":     {os.Getenv("GOOGLE_CLIENT_ID")},
		"client_secret": {os.Getenv("GOOGLE_CLIENT_SECRET")},
		"redirect_uri":  {os.Getenv("GOOGLE_REDIRECT_URI")},
		"grant_type":    {"authorization_code"},
	})

	if err != nil {
		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    500,
			Status:  "error",
			Message: "google exchange failed",
			Data:    nil,
		})
		return
	}

	defer resp.Body.Close()

	var tokenRes map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&tokenRes)

	IdToken := tokenRes["id_token"].(string)
	googleUser, err := VerifyGoogleIDToken(IdToken)

	if err != nil {
		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    500,
			Status:  "error",
			Message: "Something went wrong. Try again later",
			Data:    nil,
		})
	}

	var findUser user.User

	initializer.DB.First(&findUser, "email = ?", googleUser.Email)

	// googlePicture := &googleUser.Picture
	// googleName := &googleUser.Name

	if findUser.ID == 0 {
		newUser := user.User{
			Email:  googleUser.Email,
			Name:   &googleUser.Name,
			Avatar: &googleUser.Picture,
		}

		if result := initializer.DB.Create(&newUser); result.Error != nil {
			ac.Controller.FormatResponse(ctx, &utils.DefaultDbFailed)
			return
		}
		ac.sendGeneratedToken(ctx, findUser)
		return
	}

	if findUser.Avatar == nil {
		findUser.Avatar = &googleUser.Picture
	}

	if findUser.Name == nil {
		findUser.Name = &googleUser.Name
	}

	initializer.DB.Save(&findUser)

	ac.sendGeneratedToken(ctx, findUser)
}

func (ac *AuthController) sendGeneratedToken(ctx *gin.Context, targetUser user.User) {
	tokenString, err := utils.GenerateToken(targetUser.ID)

	if err != nil {
		ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    500,
			Status:  "error",
			Message: "Something went wrong",
			Data:    nil,
		})
		return
	}

	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "Successfully confirmed",
		Data: gin.H{
			"token": tokenString,
		},
	})
}
