package service

import (
	"content-system/internal/dao"
	"content-system/internal/model"
	"content-system/internal/utils/result"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"time"
)

type RegistryReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname" binding:"required"`
}

type RegistryResp struct {
	Id int64 `json:"id"`
}

func (c *CmsApp) Registry(ctx *gin.Context) {
	var req RegistryReq
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	// 账号唯一性校验
	accountDao := dao.NewAccountDao(c.DB)
	exist, err := accountDao.IsExist(req.Username)
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	if exist {
		result.FailWithMsg(ctx, "账号已存在")
		return
	}
	// 密码加密
	password, err := encryptPassword(req.Password)
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
	}
	// fmt.Println("encryptPassword: ", password)
	// 数据持久化
	account := model.Account{
		Username: req.Username,
		Password: password,
		Nickname: req.Nickname,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
	}
	if err := accountDao.Create(&account); err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}

	result.SuccessWithData(ctx, RegistryResp{
		account.ID,
	})
}

func encryptPassword(password string) (string, error) {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashPassword), nil
}
