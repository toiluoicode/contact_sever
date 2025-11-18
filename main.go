package main

import (
	"github.com/toiluoicode/contact_sever/config"
	"github.com/toiluoicode/contact_sever/controller"
	"github.com/toiluoicode/contact_sever/repo"
	"github.com/toiluoicode/contact_sever/router"
	"github.com/toiluoicode/contact_sever/service"
)

func main() {

	config.ConnectDB()
	db := config.DB

	repo := repo.NewUserRepository(db)

	userService := service.NewUserService(repo)
	authService := service.NewAuthService(repo)

	userController := controller.NewUserController(userService)
	authController := controller.NewAuthController(authService)
	r := router.SetUpRouter()

	router.UserRouter(r, userController)
	router.AuthRouter(r, authController)
	r.Run(":8080")
}
