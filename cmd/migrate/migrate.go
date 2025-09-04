package main

import (
	"tchat/infrastructure/initializer"
	"tchat/internal/modules/user"
)

func init() {
	initializer.LoadEnvVariables()
	initializer.ConnectToDb()
}

func main() {
	initializer.DB.AutoMigrate(&user.User{})
}
