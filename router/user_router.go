package router

import (
	"github.com/gin-gonic/gin"
	"github.com/toiluoicode/contact_sever/controller"
)

func UserRouter(r *gin.Engine, userController *controller.UserController) {
	api := r.Group("/api")
	{
		api.POST("/users", userController.Create)
		api.GET("/user", userController.FindUser)
		api.GET("/user/:id", userController.FindById)
	}
}
