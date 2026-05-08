package model

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
}
type Bookmark struct {
	ID     int    `json:"id"`
	UserID int    `json:"user_id"`
	URL    string `json:"url"`
	Title  string `json:"title"`
}
