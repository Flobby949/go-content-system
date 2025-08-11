package api

import (
	"content-system/internal/cache"
	"content-system/internal/utils/result"
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"net/http"
)

const Authorization = "Authorization"

type SessionAuth struct {
	rdb redis.Cmdable
}

// Auth 鉴权
func (s *SessionAuth) Auth(ctx *gin.Context) {
	token := ctx.GetHeader(Authorization)
	if token == "" {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, &result.Response[any]{
			Code: -1,
			Msg:  "Token is null!",
		})
		return
	}
	// 校验token有效期
	_, err := s.rdb.Get(context.Background(), cache.AuthTokenKey(token)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, &result.Response[any]{
				Code: -1,
				Msg:  "Token has expired!",
			})
		} else {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, &result.Response[any]{
				Code: -1,
				Msg:  "Redis Server Error",
			})
		}
		return
	}
	ctx.Next()
}
