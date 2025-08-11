package service

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type CmsApp struct {
	DB    *gorm.DB
	Redis redis.Cmdable
}

func NewCmsApp(db *gorm.DB, rdb *redis.Client) *CmsApp {
	return &CmsApp{db, rdb}
}
