package repo

import (
	"github.com/toiluoicode/contact_sever/model"
	"gorm.io/gorm"
)

type userRepositoryImpl struct {
	db *gorm.DB
}

func (u *userRepositoryImpl) Create(user *model.User) error {
	if err := u.db.Create(user).Error; err != nil {
		return err
	}
	return nil
}

func (u *userRepositoryImpl) FindById(id uint) (*model.User, error) {
	var user model.User
	result := u.db.Where("id = ?", id).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (u *userRepositoryImpl) FindByName(username string) (*model.User, error) {
	var user model.User
	result := u.db.Where("user_name = ?", username).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepositoryImpl{db: db}
}
