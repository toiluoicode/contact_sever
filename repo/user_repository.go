package repo

import (
	"github.com/toiluoicode/contact_sever/model"
)

type UserRepository interface {
	FindByName(user string) (*model.User, error)
	Create(username *model.User) error
	FindById(id uint) (*model.User, error)
}
