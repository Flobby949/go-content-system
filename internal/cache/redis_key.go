package cache

import (
	"strconv"
	"time"
)

const DefaultExpire = time.Hour * 2

func AuthTokenKey(id int64) string {
	return "cms:token:" + strconv.FormatInt(id, 10)
}
