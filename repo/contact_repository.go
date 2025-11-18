package repo

import "github.com/toiluoicode/contact_sever/model"

type ContactRepository interface {
	//CRUD
	AddContact(Contact *model.Contact) error
}
