package api

import (
	"content-system/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	rootPath = "/api/cms/"
)

func CmsRoutes(r *gin.Engine) {

	cmsApp := service.NewCmsApp()

	root := r.Group(rootPath)
	{
		//  hello 欢迎接口
		root.GET("/hello", cmsApp.Hello)
	}
}
