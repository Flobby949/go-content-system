package service

import (
	"content-system/internal/dao"
	"content-system/internal/model"
	"content-system/internal/utils/result"
	"fmt"
	"github.com/gin-gonic/gin"
	"time"
)

type ContentDto struct {
	ID             int           `json:"id"`                           // 主键
	Title          string        `json:"title" binding:"required"`     // 内容标题
	VideoURL       string        `json:"video_url" binding:"required"` // 视频播放URL
	Author         string        `json:"author" binding:"required"`    // 作者
	Description    string        `json:"description"`                  // 内容描述
	Thumbnail      string        `json:"thumbnail"`                    // 封面图URL
	Category       string        `json:"category"`                     // 内容分类
	Duration       time.Duration `json:"duration"`                     // 内容时长
	Resolution     string        `json:"resolution"`                   // 分辨率 如720p、1080p
	FileSize       int64         `json:"fileSize"`                     // 文件大小
	Format         string        `json:"format"`                       // 文件格式 如MP4、AVI
	Quality        int           `json:"quality"`                      // 视频质量 1-高清 2-标清
	ApprovalStatus int           `json:"approval_status"`              // 审核状态 1-审核中 2-审核通过 3-审核不通过
}

func (c *CmsApp) SaveOrUpdate(ctx *gin.Context) {
	var contentDto ContentDto
	if err := ctx.ShouldBindJSON(&contentDto); err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	contentDao := dao.NewContentDao(c.DB)
	if contentDto.ID <= 0 {
		// 新增
		if err := insertContent(contentDto, contentDao); err != nil {
			result.FailWithMsg(ctx, err.Error())
			return
		}
	} else {
		// 更新
		if err := UpdateContent(contentDto, contentDao); err != nil {
			result.FailWithMsg(ctx, err.Error())
			return
		}
	}
	result.Success(ctx)
}

func insertContent(contentDto ContentDto, contentDao *dao.ContentDao) error {
	contentDetail := model.ContentDetail{
		Title:          contentDto.Title,
		VideoURL:       contentDto.VideoURL,
		Author:         contentDto.Author,
		Description:    contentDto.Description,
		Thumbnail:      contentDto.Thumbnail,
		Category:       contentDto.Category,
		Duration:       contentDto.Duration,
		Resolution:     contentDto.Resolution,
		FileSize:       contentDto.FileSize,
		Format:         contentDto.Format,
		Quality:        contentDto.Quality,
		ApprovalStatus: contentDto.ApprovalStatus,
		UpdatedAt:      time.Now(),
		CreatedAt:      time.Now(),
	}
	return contentDao.Insert(&contentDetail)
}
func UpdateContent(contentDto ContentDto, contentDao *dao.ContentDao) error {
	contentDetail := model.ContentDetail{
		ID:             contentDto.ID,
		Title:          contentDto.Title,
		VideoURL:       contentDto.VideoURL,
		Author:         contentDto.Author,
		Description:    contentDto.Description,
		Thumbnail:      contentDto.Thumbnail,
		Category:       contentDto.Category,
		Duration:       contentDto.Duration,
		Resolution:     contentDto.Resolution,
		FileSize:       contentDto.FileSize,
		Format:         contentDto.Format,
		Quality:        contentDto.Quality,
		ApprovalStatus: contentDto.ApprovalStatus,
		UpdatedAt:      time.Now(),
	}
	return contentDao.Update(&contentDetail)
}

type ContentId struct {
	ID int `uri:"id"`
}

func (c *CmsApp) Detail(ctx *gin.Context) {
	var query ContentId
	if err := ctx.ShouldBindUri(&query); err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	if query.ID <= 0 {
		result.FailWithMsg(ctx, "Id is required")
		return
	}
	contentDao := dao.NewContentDao(c.DB)
	detail, err := contentDao.QueryById(query.ID)
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	result.SuccessWithData(ctx, detail)
}

func (c *CmsApp) Delete(ctx *gin.Context) {
	var query ContentId
	if err := ctx.ShouldBindUri(&query); err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	fmt.Println(query)
	if query.ID <= 0 {
		result.FailWithMsg(ctx, "Id is required")
		return
	}
	contentDao := dao.NewContentDao(c.DB)
	exist, err := contentDao.IsExist(query.ID)
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	if !exist {
		result.FailWithMsg(ctx, "this record is not exist")
		return
	}
	err = contentDao.DeleteById(query.ID)
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	result.Success(ctx)
}

type ContentQuery struct {
	Page  int    `form:"page" binding:"required"`
	Size  int    `form:"size" binding:"required"`
	Title string `form:"title"`
}

type ContentPageResult struct {
	List  []*model.ContentDetail `json:"list"`
	Total int64                  `json:"total"`
}

func (c *CmsApp) Page(ctx *gin.Context) {
	var query ContentQuery
	if err := ctx.ShouldBind(&query); err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	contentDao := dao.NewContentDao(c.DB)
	dataList, total, err := contentDao.Page(&dao.ContentQueryParam{
		Page:  query.Page,
		Size:  query.Size,
		Title: query.Title,
	})
	if err != nil {
		result.FailWithMsg(ctx, err.Error())
		return
	}
	result.SuccessWithData(ctx, ContentPageResult{
		List:  dataList,
		Total: total,
	})
}
