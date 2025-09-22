package chat

import (
	"tchat/internal/modules/user"

	"gorm.io/gorm"
)

type Chat struct {
	gorm.Model
	Name     *string     `json:"name" gorm:"size:255"`
	IsGroup  bool       `json:"is_group" gorm:"default:false"`
	Type     string     `json:"type" gorm:"size:20;default:private"` // private / group / channel
	Users    []ChatUser `gorm:"constraint:OnDelete:CASCADE;" json:"users"`
	Messages []Message  `gorm:"constraint:OnDelete:CASCADE;" json:"messages"`
}

type ChatUser struct {
	gorm.Model
	ChatID uint      `json:"chat_id" gorm:"not null;index"`
	UserID uint      `json:"user_id" gorm:"not null;index"`
	Role   *string   `json:"role" gorm:"size:50;default:member"`
	User   user.User `json:"user" gorm:"foreignKey:UserID"`
}

type Message struct {
	gorm.Model
	ChatID  uint   `json:"chat_id" gorm:"not null;index"`
	UserID  uint   `json:"user_id" gorm:"not null;index"`
	Content string `json:"content" gorm:"type:text;not null"`
	Type    string `json:"type" gorm:"size:20;default:text"` // text, image, video
}
