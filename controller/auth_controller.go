package controller

import (
	"github.com/gin-gonic/gin"
	dto "github.com/toiluoicode/contact_sever/DTO"
	"github.com/toiluoicode/contact_sever/service"
)

type AuthController struct {
	service service.AuthService
}

func NewAuthController(service service.AuthService) *AuthController {
	return &AuthController{service: service}
}
func (au *AuthController) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{
			"erorr": "invalid request",
		})
		return
	}
	token, err := au.service.Login(req.Username, req.Password)
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "password or username uncorret",
		})
		return
	}
	ctx.JSON(200, gin.H{
		"token": token,
	})

}
