package dto

type CreateUser struct {
	Name     string `json:"username"`
	Password string `json:"password"`
}
