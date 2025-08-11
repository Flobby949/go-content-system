package service

import (
	"context"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type CmsApp struct {
	DB    *gorm.DB
	Redis *redis.Client
}

func NewCmsApp() *CmsApp {
	cms := &CmsApp{}
	cms.connDB()
	cms.connRdb()
	return cms
}

func (c *CmsApp) connDB() {
	var dbUrl = "root:kobe24@tcp(127.0.0.1:3306)/?charset=utf8mb4&parseTime=True&loc=Local"
	mysqlDB, err := gorm.Open(mysql.Open(dbUrl))
	if err != nil {
		panic(err)
	}
	db, err := mysqlDB.DB()
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	c.DB = mysqlDB
}

func (c *CmsApp) connRdb() {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		panic(err)
	}

	c.Redis = rdb
}
