package service

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type CmsApp struct {
	DB *gorm.DB
}

func NewCmsApp() *CmsApp {
	cms := &CmsApp{}
	cms.connDB()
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
