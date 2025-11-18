package router

import (
	"github.com/gin-gonic/gin"
	"github.com/toiluoicode/contact_sever/controller"
)

func AuthRouter(r *gin.Engine, authControler *controller.AuthController) {
	api := r.Group("/auth")
	{
		api.POST("/login", authControler.Login)
	}
}
