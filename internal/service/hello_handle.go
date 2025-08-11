package service

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type HelloReq struct {
	Name string `json:"name" binding:"required"`
}

type HelloResp struct {
	Message string `json:"message"`
}

func (c *CmsApp) Hello(ctx *gin.Context) {
	var req HelloReq
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": HelloResp{
			Message: "hello " + req.Name,
		},
	})
}
