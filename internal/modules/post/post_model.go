package post

import (
	"gorm.io/gorm"
)

type Post struct {
	gorm.Model
	Title string `json:"title"`
	Body  string `json:"body"`
	TagID *uint  `json:"tag_id"`
	// Tag   *Tag   `json:"tag" gorm:"foreignKey:TagID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

// TagID *uint  `json:"tag_id"` // nullable
// TagID  uint // не nullable
