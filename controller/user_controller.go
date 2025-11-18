package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	dto "github.com/toiluoicode/contact_sever/DTO"
	"github.com/toiluoicode/contact_sever/model"
	"github.com/toiluoicode/contact_sever/service"
)

type UserController struct {
	service service.UserService
}

func NewUserController(service service.UserService) *UserController {
	return &UserController{service}
}
func (uc *UserController) Create(ctx *gin.Context) {
	var CreateUser dto.CreateUser
	if err := ctx.ShouldBind(&CreateUser); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
	}
	user := model.User{
		UserName: CreateUser.Name,
		Password: CreateUser.Password,
	}
	if err := user.SetPasswordHash(CreateUser.Password); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "cannot hash password",
		})
	}

	if err := uc.service.Create(&user); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
	}
	ctx.JSON(200, gin.H{
		"message": "User create successfully",
	})
}
func (u *UserController) FindUser(c *gin.Context) {
	username := c.Query("username")
	user, err := u.service.FindByName(username)
	if err != nil {
		c.JSON(404, gin.H{
			"error": "user not found",
		})
	}
	c.JSON(200, dto.CreateUser{
		Name: user.UserName,
	})
}
func (u *UserController) FindById(c *gin.Context) {
	idStr := c.Param("id")
	idUnit64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{
			"erorr": " id error  ",
		})
	}
	user, err := u.service.FindById(uint(idUnit64))
	DTOuser := dto.CreateUser{
		Name: user.UserName,
	}
	if err != nil {
		c.JSON(404, gin.H{
			"error": "User not found ",
		})
	}
	c.JSON(200, DTOuser)
}
