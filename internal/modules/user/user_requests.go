package user


type UpdateProfileRequest struct {
	Name      string `validate:"required,max=255" form:"name"`
	Nickname  string `validate:"required,max=255" form:"nickname"`
	Age       string `validate:"omitempty,numeric" form:"age"`
	Birthdate string `validate:"required,datetime=2006-01-02" form:"birthdate"`
}

type SearchProfileRequest struct {
	Query      string `validate:"required,max=255" form:"q"`
}