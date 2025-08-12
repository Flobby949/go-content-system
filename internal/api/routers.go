package api

import (
	"content-system/internal/service"
	"context"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"time"
)

const (
	rootPath   = "/api/cms"
	noAuthPath = "/out/api/cms"
)

func CmsRoutes(r *gin.Engine) {
	db := connDB()
	rdb := connRdb()
	cmsApp := service.NewCmsApp(db, rdb)

	session := &SessionAuth{rdb}

	root := r.Group(rootPath).Use(session.Auth)
	{
		//  hello 欢迎接口
		root.GET("/hello", cmsApp.Hello)
		root.POST("/content", cmsApp.SaveOrUpdate)
		root.GET("/content/:id", cmsApp.Detail)
		root.DELETE("/content/:id", cmsApp.Delete)
		root.GET("/content", cmsApp.Page)
	}

	noAuth := r.Group(noAuthPath)
	{
		//  登陆
		noAuth.POST("/login", cmsApp.Login)
		noAuth.POST("/register", cmsApp.Registry)
	}
}

func connDB() *gorm.DB {
	var dbUrl = "root:kobe24@tcp(127.0.0.1:3306)/?charset=utf8mb4&parseTime=True&loc=Local"
	mysqlDB, err := gorm.Open(mysql.Open(dbUrl))
	if err != nil {
		panic(err)
	}
	db, err := mysqlDB.DB()
	if err != nil {
		panic(err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(2 * time.Hour)
	return mysqlDB
}

func connRdb() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		panic(err)
	}

	return rdb
}
