package repo

import (
	"github.com/toiluoicode/contact_sever/model"
	"gorm.io/gorm"
)

type ContactRepositoryImp struct {
	repo *gorm.DB
}

// AddContact implements ContactRepository.
func (c *ContactRepositoryImp) AddContact(Contact *model.Contact) error {
	panic("unimplemented")
}

func NewContactReposiory(db *gorm.DB) ContactRepository {
	return &ContactRepositoryImp{db}
}
