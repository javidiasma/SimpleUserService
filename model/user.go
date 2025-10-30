package model

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"name"`
	Phone    string `json:"phone"`
}
