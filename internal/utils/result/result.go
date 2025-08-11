package result

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type Response[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data,omitempty"` // T 的零值会被编码，空值可配合 omitempty
}

func Success(ctx *gin.Context) {
	ctx.AbortWithStatusJSON(http.StatusOK, Response[any]{
		Code: 0,
		Msg:  "ok",
	})
}

func SuccessWithData[T any](c *gin.Context, data T) {
	c.AbortWithStatusJSON(http.StatusOK, Response[T]{
		Code: 0,
		Msg:  "ok",
		Data: data,
	})
}

func Fail(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, Response[any]{
		Code: -1,
		Msg:  "请求失败",
	})
}

func FailWithMsg(ctx *gin.Context, errMsg string) {
	ctx.JSON(http.StatusOK, Response[any]{
		Code: -1,
		Msg:  errMsg,
	})
}
