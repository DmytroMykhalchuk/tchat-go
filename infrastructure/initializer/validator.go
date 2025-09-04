package initializer

import "github.com/go-playground/validator/v10"

var Validate *validator.Validate;

func InitValidating(){
	Validate = validator.New(validator.WithRequiredStructEnabled())
}