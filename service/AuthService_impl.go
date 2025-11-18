package service

import (
	"errors"

	"github.com/toiluoicode/contact_sever/repo"
	"github.com/toiluoicode/contact_sever/utils"
)

type AuthServiceImpl struct {
	repo repo.UserRepository
}

// Login implements AuthService.
func (a *AuthServiceImpl) Login(userName string, password string) (string, error) {
	user, err := a.repo.FindByName(userName)
	if err != nil {
		return "", err
	}
	if !user.CheckPassword(password) {
		return "", errors.New("is incorect passsword")
	}
	token, err := utils.GenerateToken(user.ID, user.UserName)
	if err != nil {
		return "", err
	}
	return token, nil
}

func NewAuthService(au repo.UserRepository) AuthService {
	return &AuthServiceImpl{au}
}
