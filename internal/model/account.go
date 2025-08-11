package model

import "time"

type Account struct {
	ID       int64     `gorm:"column:id;primary_key"`
	Username string    `gorm:"column:username"`
	Password string    `gorm:"column:password"`
	Nickname string    `gorm:"column:nickname"`
	CreateAt time.Time `gorm:"column:created_at"`
	UpdateAt time.Time `gorm:"column:updated_at"`
}

func (a Account) TableName() string {
	return "db_cms.t_account"
}
