package dao

import (
	"content-system/internal/model"
	"errors"
	"fmt"
	"gorm.io/gorm"
)

type AccountDao struct {
	db *gorm.DB
}

func NewAccountDao(db *gorm.DB) *AccountDao {
	return &AccountDao{db}
}

func (a *AccountDao) Create(account *model.Account) error {
	err := a.db.Create(account).Error
	if err != nil {
		fmt.Println("AccountDao Create err: ", err)
		return err
	}
	return nil
}

func (a *AccountDao) IsExist(username string) (bool, error) {
	var account model.Account
	err := a.db.Where("username = ?", username).First(&account).Error
	// 没有找到这个数据
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		fmt.Println("AccountDao IsExist err: ", err)
		return false, err
	}
	return true, nil
}

func (a *AccountDao) QueryByUsername(username string) (*model.Account, error) {
	var account model.Account
	err := a.db.Where("username = ?", username).First(&account).Error
	// 没有找到这个数据
	if err != nil {
		fmt.Println("AccountDao IsExist err: ", err)
		return nil, err
	}

	return &account, nil
}
