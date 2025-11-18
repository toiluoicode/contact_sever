package service

import (
	"github.com/toiluoicode/contact_sever/model"
)

type UserService interface {
	FindByName(userName string) (*model.User, error)
	Create(user *model.User) error
	FindById(id uint) (*model.User, error)
}
