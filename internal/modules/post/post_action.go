package post

import (
	"net/http"
	"tchat/infrastructure/initializer"
	"tchat/internal/utils"
)

type PostAction struct {
}

func (ta *PostAction) Create(reqBody *PostIndexRequest) utils.ApiResponse {
	post := Post{Title: reqBody.Title, Body: reqBody.Body}

	if result := initializer.DB.Create(&post); result.Error != nil {
		return utils.DefaultDbFailed
	}

	return utils.ApiResponse{
		Status:  "success",
		Message: "Post created",
		Code:    http.StatusOK,
		Data:    post,
	}
}

func (ta *PostAction) Index() utils.ApiResponse {
	var posts []Post

	initializer.DB.Find(&posts)

	return utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "Successfully loaded",
		Data:    posts,
	}
}

func (ta *PostAction) Show(id string) utils.ApiResponse {
	var post Post

	initializer.DB.First(&post, id)

	return utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "success",
		Data:    post,
	}
}

func (ta *PostAction) Update(id string, reqBody *PostUpdateRequest) utils.ApiResponse {
	var post Post

	initializer.DB.First(&post, id)

	initializer.DB.Model(&post).Updates(Post{
		Title: reqBody.Title,
		Body:  reqBody.Body,
	})

	return utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "Successfully updated",
		Data:    post,
	}
}

func (ta *PostAction) Delete(id string) utils.ApiResponse {
	initializer.DB.Delete(&Post{}, id)

	return utils.ApiResponse{
		Code:    http.StatusOK,
		Status:  "success",
		Message: "Successfully deleted",
		Data:    nil,
	}
}
