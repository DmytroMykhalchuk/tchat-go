package user

import (
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	"tchat/infrastructure/initializer"
	"tchat/internal/utils"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	Controller *utils.BaseController
}

func (ac *UserController) UpdateProfile(ctx *gin.Context) {
	userAny, _ := ctx.Get("user")
	user := userAny.(User)

	reqBody, ok := utils.BindAndValidateMultipart[UpdateProfileRequest](ctx)
	if !ok {
		return
	}

	if reqBody.Age != "" {
		age, err := reqBody.GetAge()
		if err != nil {
			ctx.JSON(http.StatusBadRequest, utils.ApiResponse{
				Code:    http.StatusBadRequest,
				Status:  "error",
				Message: err.Error(),
				Data:    nil,
			})
			return
		}
		ageInt, _ := strconv.Atoi(*age)
		formattedAge := uint8(ageInt)
		user.Age = &formattedAge
	}

	birthdate, err := reqBody.GetBirthdate()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, utils.ApiResponse{
			Code:    http.StatusBadRequest,
			Status:  "error",
			Message: err.Error(),
			Data:    nil,
		})
		return
	}
	user.Birthdate = birthdate

	user.Name = &reqBody.Name
	user.Nickname = &reqBody.Nickname

	avatar, _ := ctx.FormFile("avatar")
	if err := ValidateAvatar(avatar); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, utils.ApiResponse{
			Code:    http.StatusUnprocessableEntity,
			Status:  "error",
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	if avatar == nil {
		user.Avatar = nil
	} else {
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), avatar.Filename)
		path := "./public/storage/avatars/" + filename
		if err := ctx.SaveUploadedFile(avatar, path); err != nil {
			ctx.JSON(http.StatusInternalServerError, utils.ApiResponse{
				Code:    http.StatusInternalServerError,
				Status:  "error",
				Message: "Failed to save avatar",
				Data:    nil,
			})
			return
		}
		user.Avatar = &filename
	}

	if err := initializer.DB.Save(&user).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.ApiResponse{
			Code:    http.StatusInternalServerError,
			Status:  "error",
			Message: "Failed to update profile",
			Data:    nil,
		})
		return
	}

	var birthdateStr string
	if user.Birthdate != nil {
		birthdateStr = user.Birthdate.Format("2006-01-02")
	}

	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "Profile updated successfully",
		Data: UserMeResponse{
			Id:        user.ID,
			Email:     user.Email,
			Nickname:  user.Nickname,
			Name:      user.Name,
			Avatar:    user.GetPicture(),
			Age:       user.Age,
			Birthdate: birthdateStr,
		},
	})
}

func (ac *UserController) Me(ctx *gin.Context) {
	userAny, _ := ctx.Get("user")
	user := userAny.(User)

	var birthdate string
	if user.Birthdate != nil {
		birthdate = user.Birthdate.Format("2006-01-02")
	} else {
		birthdate = ""
	}
	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "Success",
		Data: UserMeResponse{
			Id:        user.ID,
			Email:     user.Email,
			Nickname:  user.Nickname,
			Name:      user.Name,
			Avatar:    user.GetPicture(),
			Age:       user.Age,
			Birthdate: birthdate,
		},
	})
}

func (ac *UserController) DeleteProfile(ctx *gin.Context) {
	userAny, _ := ctx.Get("user")
	user := userAny.(User)

	initializer.DB.Unscoped().Delete(&user)

	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "Success",
		Data:    nil,
	})
}

func (ac *UserController) SearchProfile(ctx *gin.Context) {
	reqBody, ok := utils.BindAndValidateForm[SearchProfileRequest](ctx)
	if !ok {
		return
	}

	userAny, _ := ctx.Get("user")
	user := userAny.(User)

	var findUsers []User

	initializer.DB.
		Where("nickname LIKE ?", "%"+reqBody.Query+"%").
		Where("id != ?", user.ID).Find(&findUsers)

	responses := make([]UserMeResponse, 0, len(findUsers))
	for _, u := range findUsers {
		responses = append(responses, UserMeResponse{
			Id:       u.ID,
			Nickname: u.Nickname,
			Name:     u.Name,
			Avatar:   u.GetPicture(),
		})
	}

	ac.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "Success",
		Data:    responses,
	})
}

func (r *UpdateProfileRequest) GetAge() (*string, error) {
	if r.Age == "" {
		return nil, nil
	}

	age, err := strconv.Atoi(r.Age)
	if err != nil {
		return nil, errors.New("invalid age format")
	}

	if age < 12 || age > 200 {
		return nil, errors.New("age must be between 12 and 200")
	}

	return &r.Age, nil
}

func (r *UpdateProfileRequest) GetBirthdate() (*time.Time, error) {
	if r.Birthdate == "" {
		return nil, errors.New("birthdate is required")
	}

	birthdate, err := time.Parse("2006-01-02", r.Birthdate)
	if err != nil {
		return nil, errors.New("invalid birthdate format")
	}

	return &birthdate, nil
}

func ValidateAvatar(avatar *multipart.FileHeader) error {
	if avatar == nil {
		return nil
	}

	if avatar.Size > 2*1024*1024 {
		return errors.New("avatar file too large (max 2MB)")
	}

	contentType := avatar.Header.Get("Content-Type")
	if contentType != "image/jpeg" && contentType != "image/png" {
		return errors.New("invalid file type. Only JPEG and PNG allowed")
	}

	return nil
}
