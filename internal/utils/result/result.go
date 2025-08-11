package result

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func Success(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
	})
}
func SuccessWithData(ctx *gin.Context, data interface{}) {
	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": data,
	})
}

func Fail(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"code": -1,
		"msg":  "请求失败",
	})
}

func FailWithMsg(ctx *gin.Context, errMsg string) {
	ctx.JSON(http.StatusOK, gin.H{
		"code": -1,
		"msg":  errMsg,
	})
}
