package model

type Contact struct {
	ID    uint `gorm:"primarykey"`
	Name  string
	Phone string
	User  []User `gorm:"many2many:user_contact"`
}
