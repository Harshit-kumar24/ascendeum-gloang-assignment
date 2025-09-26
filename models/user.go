package models

type User struct {
	UserId   int    `json:"userId"`
	Username string `json:"username"`
	Answer   string `json:"answer"`
}
