package chat

import (
	"strconv"
	"tchat/infrastructure/initializer"
	"tchat/internal/modules/user"
	"tchat/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ChatController struct {
	Controller *utils.BaseController
}

func (cc *ChatController) ListChats(ctx *gin.Context) {
	userAny, _ := ctx.Get("user")
	currentUser := userAny.(user.User)

	var chats []Chat
	initializer.DB.
		Joins("JOIN chat_users ON chat_users.chat_id = chats.id").
		Where("chat_users.user_id = ?", currentUser.ID).
		Preload("Users").
		Find(&chats)

	cc.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    200,
		Status:  "success",
		Message: "Successfully loaded",
		Data:    chats,
	})
}

func (cc *ChatController) CheckChat(ctx *gin.Context) {
	userAny, _ := ctx.Get("user")
	authUser := userAny.(user.User)
	userId := ctx.Param("userId")

	var chatIds []uint
	initializer.DB.
		Joins("JOIN chat_users ON chat_users.chat_id = chats.id").
		Where("chat_users.user_id = ?", authUser.ID).
		Pluck("chats.id", &chatIds)

	var chatCompanion ChatUser

	err := initializer.DB.Where("user_id = ?", userId).Where("chat_id IN ?", chatIds).First(&chatCompanion)

	if err == nil {
		cc.Controller.FormatResponse(ctx, &utils.ApiResponse{
			Code:    200,
			Status:  "success",
			Message: "Successfully loaded",
			Data: CheckChatFoundResponse{
				ChatId: chatCompanion.ChatID,
			},
		})
		return
	}

	var newCompanion user.User
	userError := initializer.DB.First(&newCompanion, userId).Error

	if userError != nil {
		cc.Controller.FormatResponse(ctx, &utils.NotFoundResponse)
		return
	}

	cc.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    200,
		Status:  "success",
		Message: "Successfully loaded",
		Data: CheckChatResponse{
			User: ChatUserResponse{
				Id:       newCompanion.ID,
				Email:    newCompanion.Email,
				Nickname: newCompanion.Nickname,
				Name:     newCompanion.Name,
				Avatar:   newCompanion.Avatar,
			},
		},
	})
}

// GET /chats/:id
func (cc *ChatController) ShowChat(ctx *gin.Context) {
	chatID := ctx.Param("id")
	userAny, _ := ctx.Get("user")
	authUser := userAny.(user.User)

	var chat Chat
	err := initializer.DB.
    Preload("Users", func(db *gorm.DB) *gorm.DB {
        return db.Where("user_id != ?", authUser.ID)
    }).
    Preload("Users.User").
		Preload("Messages", func(db *gorm.DB) *gorm.DB {
			return db.Order("id desc").Limit(20)
		}).
		First(&chat, chatID).Error

	if err != nil {
		cc.Controller.FormatResponse(ctx, &utils.NotFoundResponse)
		return
	}

	cc.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    200,
		Status:  "success",
		Message: "Successfully loaded",
		Data: ShowChatResponse{
			Messages: ChatMessagesResource(chat.Messages),
			User:     ChatUsersResource(chat.Users)[0],
		},
	})
}

func (cc *ChatController) GetMessages(ctx *gin.Context) {
	chatID := ctx.Param("id")

	limitStr := ctx.DefaultQuery("limit", "20")
	pageStr := ctx.DefaultQuery("page", "1")

	limit, _ := strconv.Atoi(limitStr)
	page, _ := strconv.Atoi(pageStr)
	offset := (page - 1) * limit

	var messages []Message
	err := initializer.DB.
		Where("chat_id = ?", chatID).
		Order("id desc").
		Limit(limit).
		Offset(offset).
		Find(&messages).Error

	if err != nil {
		cc.Controller.FormatResponse(ctx, &utils.DefaultDbFailed)
		return
	}

	cc.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    200,
		Status:  "success",
		Message: "Successfully loaded",
		Data: gin.H{
			"messages": ChatMessagesResource(messages),
			"page":     page,
			"limit":    limit,
		},
	})
}

func (cc *ChatController) CreateChat(ctx *gin.Context) {
	reqBody, ok := utils.BindAndValidateJSON[CreateChatRequest](ctx)
	if !ok {
		return
	}

	var count int64
	initializer.DB.Model(&user.User{}).Where("id = ?", reqBody.TargetUserId).Count(&count)

	if count <= 0 {
		cc.Controller.FormatResponse(ctx, &utils.NotFoundResponse)
		return
	}

	chat := Chat{
		Name:    reqBody.Name,
		IsGroup: reqBody.IsGroup,
	}

	initializer.DB.Create(&chat)

	userAny, _ := ctx.Get("user")
	authUser := userAny.(user.User)

	initializer.DB.Create(&ChatUser{
		ChatID: chat.ID,
		UserID: authUser.ID,
	})

	initializer.DB.Create(&ChatUser{
		ChatID: chat.ID,
		UserID: uint(reqBody.TargetUserId),
	})

	initializer.DB.Create(&Message{
		ChatID:  chat.ID,
		UserID:  uint(reqBody.TargetUserId),
		Type:    "text",
		Content: *reqBody.InititalMessage,
	})

	cc.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    201,
		Status:  "success",
		Message: "New Chat created",
		Data: StoreChatResponse{
			ChatId: chat.ID,
		},
	})
}

// POST /chats/:id/messages
func (cc *ChatController) SendMessage(ctx *gin.Context) {
	chatID, _ := strconv.Atoi(ctx.Param("id"))
	userAny, _ := ctx.Get("user")
	authUser := userAny.(user.User)

	reqBody, ok := utils.BindAndValidateJSON[StoreMessage](ctx)
	if !ok {
		return
	}

	message := Message{
		ChatID:  uint(chatID),
		UserID:  authUser.ID,
		Type:    reqBody.Type,
		Content: reqBody.Content,
	}

	initializer.DB.Create(&message)

	cc.Controller.FormatResponse(ctx, &utils.ApiResponse{
		Code:    201,
		Status:  "success",
		Message: "Succcessfully created",
		Data: ChatMessageResponse{
			Id:      message.ID,
			Type:    message.Type,
			Content: message.Content,
		},
	})
}
