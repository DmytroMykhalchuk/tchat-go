package post

type PostResponse struct {
	Id    int    `json:"id"`
	Title string `json:"name"`
	Body  string `json:"body"`
}
