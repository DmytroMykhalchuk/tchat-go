package user

import (
	"tchat/internal/utils"
	"time"

	"gorm.io/gorm"
)

const avatarPath = "public/storage/avatars/"

type User struct {
	gorm.Model
	Email           string     `json:"email" gorm:"uniqueIndex;size:255;not null"`
	Nickname        *string    `json:"nickname" gorm:"uniqueIndex;size:255"`
	Name            *string    `json:"name" gorm:"size:255"`
	Avatar          *string    `json:"avatar" gorm:"size:255"`
	Age             *uint8     `json:"age"`
	Birthdate       *time.Time `json:"birthday"`
	LoginCode       *string    `json:"loginCode"`
	LoginCodeSendAt *time.Time `json:"loginCodeSendAt"`
}

func (u *User) GetPicture() *string {
	if u.Avatar == nil || *u.Avatar == "" {
		return nil
	}
	path := avatarPath + *u.Avatar
	url := utils.Asset(path)
	return &url
}
