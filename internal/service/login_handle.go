package service

import (
	"content-system/internal/cache"
	"content-system/internal/dao"
	"content-system/internal/utils/result"
	"context"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type LoginReq struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResp struct {
	Id       int64  `json:"id"`
	Nickname string `json:"nickname"`
	Token    string `json:"token"`
}

func (c *CmsApp) Login(ctx *gin.Context) {
	var req LoginReq
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	// 根据用户名找到这个用户
	accountDao := dao.NewAccountDao(c.DB)
	account, err := accountDao.QueryByUsername(req.Account)
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}

	// 校验密码
	if err := bcrypt.CompareHashAndPassword([]byte(account.Password), []byte(req.Password)); err != nil {
		result.FailWithMsg(ctx, "密码错误")
		return
	}

	// 登陆成功，生成token，持久化token
	token, err := c.generateToken(context.Background(), account.ID)
	if err != nil {
		result.FailWithMsg(ctx, "Token持久化异常")
		return
	}

	// 返回
	result.SuccessWithData(ctx, LoginResp{
		account.ID,
		account.Nickname,
		token,
	})
}

func (c *CmsApp) generateToken(ctx context.Context, pkId int64) (string, error) {
	// 生成token
	token := uuid.New().String()
	// 持久化token
	err := c.Redis.Set(ctx, cache.AuthUserIdKey(pkId), token, cache.DefaultExpire).Err()
	if err != nil {
		return "", err
	}
	// 记录一个token为key的数据，方便鉴权查询
	return token, c.Redis.Set(ctx, cache.AuthTokenKey(token), pkId, cache.DefaultExpire).Err()
}
