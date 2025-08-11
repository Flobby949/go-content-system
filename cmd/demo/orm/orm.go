package main

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"time"
)

type Demo struct {
	ID      int       `gorm:"column:id;primary_key"`
	Name    string    `gorm:"column:name"`
	Account string    `gorm:"column:account"`
	Ct      time.Time `gorm:"column:create_time"`
}

func (d Demo) TableName() string {
	return "t_demo"
}

func main() {
	db := connDB()
	var demoList []Demo
	if err := db.Table("t_demo").Find(&demoList).Error; err != nil {
		fmt.Println("异常：", err)
		return
	}
	fmt.Println(demoList)
}

var database = "root:kobe24@tcp(127.0.0.1:3306)/db_cms?charset=utf8mb4&parseTime=True&loc=Local"

func connDB() *gorm.DB {
	mysqlDB, err := gorm.Open(mysql.Open(database))
	if err != nil {
		panic(err)
	}

	db, err := mysqlDB.DB()
	if err != nil {
		panic(err)
	}

	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)

	return mysqlDB.Debug()
}
