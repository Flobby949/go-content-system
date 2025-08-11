package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

const SessionKey = "session_id"

type SessionAuth struct {
}

// TODO 鉴权待实现
func (s *SessionAuth) Auth(ctx *gin.Context) {
	sessionId := ctx.GetHeader(SessionKey)
	if sessionId == "" {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, "session is null")
		return
	}
	fmt.Println("session id :", sessionId)
	ctx.Next()
}
