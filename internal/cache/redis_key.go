package cache

import (
	"strconv"
	"time"
)

const DefaultExpire = time.Hour * 2

func AuthTokenKey(token string) string {
	return "cms:token:" + token
}

func AuthUserIdKey(id int64) string {
	return "cms:userId:" + strconv.FormatInt(id, 10)
}
