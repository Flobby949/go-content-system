package service

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func (c *CmsApp) Hello(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "ok",
	})
}
