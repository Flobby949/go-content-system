package api

import (
	"content-system/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	rootPath   = "/api/cms/"
	noAuthPath = "/out/api/cms"
)

func CmsRoutes(r *gin.Engine) {

	cmsApp := service.NewCmsApp()

	session := &SessionAuth{}

	root := r.Group(rootPath).Use(session.Auth)
	{
		//  hello 欢迎接口
		root.GET("/hello", cmsApp.Hello)
	}

	noAuth := r.Group(noAuthPath)
	{
		//  登陆
		noAuth.POST("login", cmsApp.Login)
		noAuth.POST("register", cmsApp.Registry)
	}
}
