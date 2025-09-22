package chat

type SendMessageRequest struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

type CreateChatRequest struct {
	Name            *string `json:"name" validate:"omitempty,max=255"`
	IsGroup         bool    `json:"is_group"`
	TargetUserId    int     `json:"target_user_id" validate:"required"`
	InititalMessage *string `json:"initial_message"`
}

type StoreMessage struct {
	Type    string `json:"type" validated:"max=100"`
	Content string `json:"content" validated:"required,max=1000"`
}
