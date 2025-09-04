package auth

type LoginUserRequest struct {
	Email string `validate:"required,max=255" json:"email"`
}

type RegisterUserRequest struct {
	Email string `validate:"required,email,max=255" json:"email"`
	// Password string `validate:"required,max=255" json:"password"`
}

type ConfirmEmailCode struct {
	Email string `validate:"required,max=255" json:"email"`
	Code  string `validate:"required,max=10" json:"code"`
}

type GoogleAuthRequest struct {
	AuthCode  string `validate:"required" json:"authCode"`
}
