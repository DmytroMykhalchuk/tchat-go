package auth

import (
	"tchat/internal/utils"
)

func SendLoginCodeMail(code, email string) error {
	mailer := utils.InitEmail()

	return mailer.Send(
		email,
		"Hello from TChat",
		"",
		"<h1>Login code!</h1><p><strong>"+code+"<strong></p>",
	)
}
