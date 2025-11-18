package config

import (
	"log"

	"github.com/toiluoicode/contact_sever/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "host=localhost user=postgres password=123456 dbname=contact_sever port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("cannot connect with db")
	}
	DB = db
	db.AutoMigrate(&model.User{}, &model.User{})
	log.Printf("Connect with DB")
}
