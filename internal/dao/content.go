package dao

import (
	"content-system/internal/model"
	"gorm.io/gorm"
)

type ContentDao struct {
	db *gorm.DB
}

func NewContentDao(db *gorm.DB) *ContentDao {
	return &ContentDao{db: db}
}

func (c *ContentDao) IsExist(id int) (bool, error) {
	content := &model.ContentDetail{ID: id}
	if err := c.db.First(content).Error; err != nil {
		return false, err
	}
	return content.ID > 0, nil
}

func (c *ContentDao) Insert(model *model.ContentDetail) error {
	return c.db.Create(model).Error
}

func (c *ContentDao) Update(model *model.ContentDetail) error {
	return c.db.Where("id = ?", model.ID).Updates(&model).Error
}

func (c *ContentDao) QueryById(id int) (*model.ContentDetail, error) {
	content := &model.ContentDetail{ID: id}

	if err := c.db.First(content).Error; err != nil {
		return nil, err
	}
	return content, nil
}

func (c *ContentDao) DeleteById(id int) error {
	content := &model.ContentDetail{ID: id}
	return c.db.Delete(content).Error
}

type ContentQueryParam struct {
	Page  int
	Size  int
	Title string
}

func (c *ContentDao) Page(params *ContentQueryParam) ([]*model.ContentDetail, int64, error) {
	query := c.db.Model(&model.ContentDetail{})
	if params.Title != "" {
		query.Where("title like ?", "%"+params.Title+"%")
	}

	// 计算total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := 1, 10
	if params.Page > 0 {
		page = params.Page
	}
	if params.Size > 0 {
		pageSize = params.Size
	}

	var contentList []*model.ContentDetail
	query.Offset((page - 1) * pageSize).Limit(pageSize)
	if err := query.Find(&contentList).Error; err != nil {
		return nil, 0, err
	}
	return contentList, total, nil
}

func (c *ContentDao) UpdateColumn(id int, column string, value interface{}) error {
	return c.db.Where("id = ?", id).UpdateColumn(column, value).Error
}
