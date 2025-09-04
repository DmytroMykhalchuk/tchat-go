package user

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email           string     `json:"email" gorm:"unique"`
	Name            *string    `json:"name"`
	Avatar          *string    `json:"avatar"`
	Age             *uint8     `json:"age"`
	Birthdate       *time.Time `json:"birthday"`
	LoginCode       *string    `json:"loginCode"`
	LoginCodeSendAt *time.Time `json:"loginCodeSendAt"`
}
