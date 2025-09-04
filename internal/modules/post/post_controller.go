package post

import (
	"tchat/internal/utils"

	"github.com/gin-gonic/gin"
)

type PostController struct {
	Action     *PostAction
	Controller *utils.BaseController
}

func (pc *PostController) Create(c *gin.Context) {
	reqBody, ok := utils.BindAndValidate[PostIndexRequest](c)
	if !ok {
		return
	}

	response := pc.Action.Create(reqBody)

	pc.Controller.FormatResponse(c, &response)
}

func (pc *PostController) Index(c *gin.Context) {
	response := pc.Action.Index()

	pc.Controller.FormatResponse(c, &response)
}

func (pc *PostController) Show(c *gin.Context) {
	id := c.Param("id")

	response := pc.Action.Show(id)

	pc.Controller.FormatResponse(c, &response)

}

func (pc *PostController) Update(c *gin.Context) {
	reqBody, ok := utils.BindAndValidate[PostUpdateRequest](c)
	if !ok {
		return
	}

	id := c.Param("id")

	response := pc.Action.Update(id, reqBody)

	pc.Controller.FormatResponse(c, &response)

}

func (pc *PostController) Delete(c *gin.Context) {
	id := c.Param("id")

	response := pc.Action.Delete(id)

	pc.Controller.FormatResponse(c, &response)
}
