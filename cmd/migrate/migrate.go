package main

import (
	"tchat/infrastructure/initializer"
	"tchat/internal/modules/chat"
	"tchat/internal/modules/user"
)

func init() {
	initializer.LoadEnvVariables()
	initializer.ConnectToDb()
}

func main() {
	initializer.DB.AutoMigrate(&user.User{})
	initializer.DB.AutoMigrate(&chat.ChatUser{})
	initializer.DB.AutoMigrate(&chat.Chat{})
	initializer.DB.AutoMigrate(&chat.Message{})
}
