package service

import (
	"content-system/internal/utils/result"
	"fmt"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type RegistryReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegistryResp struct {
	Id int `json:"id"`
}

func (c *CmsApp) Registry(ctx *gin.Context) {
	var req RegistryReq
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	// TODO 账号唯一性校验

	// TODO 密码加密
	password, err := encryptPassword(req.Password)
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
	}
	fmt.Println("encryptPassword: ", password)

	// TODO 数据持久化

	result.SuccessWithData(ctx, RegistryResp{
		1,
	})
}

func encryptPassword(password string) (string, error) {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashPassword), nil
}
