package post

type PostUpdateRequest struct {
	Title string `validate:"required,min=1,max:255" json:"title"`
	Body  string `validate:"required,min=1,max:1000" json:"body"`
}
