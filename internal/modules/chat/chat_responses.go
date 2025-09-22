package chat

import "tchat/internal/utils"

type ChatUserResponse struct {
	Id       uint    `json:"id"`
	Email    string  `json:"email"`
	Nickname *string `json:"nickname"`
	Name     *string `json:"name"`
	Avatar   *string `json:"avatar"`
}

type ChatMessageResponse struct {
	Id      uint   `json:"id"`
	Type    string `json:"type"`
	Content string `json:"content"`
	UserId  uint   `json:"userId"`
}

type ShowChatResponse struct {
	Messages []ChatMessageResponse `json:"messages"`
	User    ChatUserResponse    `json:"user"`
}

type StoreChatResponse struct {
	ChatId uint `json:"chatId"`
}

type CheckChatFoundResponse struct {
	ChatId uint `json:"chatId"`
}

type CheckChatResponse struct {
	User ChatUserResponse `json:"user"`
}

func ChatUsersResource(users []ChatUser) []ChatUserResponse {
	return utils.MapSlice(users, func(cu ChatUser) ChatUserResponse {
		return ChatUserResponse{
			Id:       cu.UserID,
			Name:     cu.User.Name,
			Nickname: cu.User.Nickname,
			Email:    cu.User.Email,
			Avatar:   cu.User.GetPicture(),
		}
	})
}

func ChatMessagesResource(messages []Message) []ChatMessageResponse {
	return utils.MapSlice(messages, func(m Message) ChatMessageResponse {
		return ChatMessageResponse{
			Id:      m.ID,
			Type:    m.Type,
			Content: m.Content,
			UserId:  m.UserID,
		}
	})
}
