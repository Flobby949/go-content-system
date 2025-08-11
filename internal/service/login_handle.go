package service

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResp struct {
	Id    int    `json:"id"`
	Token string `json:"token"`
}

func (c *CmsApp) Login(ctx *gin.Context) {
	var req LoginReq
	err := ctx.ShouldBindJSON(req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code": -1,
			"msg":  err.Error(),
		})
		return
	}
	if req.Username == "Flobby" && req.Password == "123456" {
		// 登陆成功
		ctx.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "ok",
			"data": LoginResp{
				1,
				"Flobby-Token",
			},
		})
	} else {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code": -1,
			"msg":  "用户名或密码错误",
		})
		return
	}
}
