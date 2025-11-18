package service

type AuthService interface {
	Login(userName string, password string) (string, error)
}
