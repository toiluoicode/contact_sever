package service

import (
	"github.com/toiluoicode/contact_sever/model"
	"github.com/toiluoicode/contact_sever/repo"
)

type UserServiceImpl struct {
	repo repo.UserRepository
}

// Create implements UserService.
func (u *UserServiceImpl) Create(user *model.User) error {
	return u.repo.Create(user)
}

// FindById implements UserService.
func (u *UserServiceImpl) FindById(id uint) (*model.User, error) {
	user, err := u.repo.FindById(id)
	if err != nil {
		return nil, err
	}
	return user, nil

}

// FindByName implements UserService.
func (u *UserServiceImpl) FindByName(usernamne string) (*model.User, error) {
	user, err := u.repo.FindByName(usernamne)
	if err != nil {
		return nil, err
	}
	return user, nil

}

func NewUserService(repo repo.UserRepository) UserService {
	return &UserServiceImpl{repo}
}
