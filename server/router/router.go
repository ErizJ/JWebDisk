package router

import (
	"cloudpan/api"
	"cloudpan/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	r.Use(middleware.CORSMiddleware())

	userAPI := api.NewUserAPI()
	fileAPI := api.NewFileAPI()
	shareAPI := api.NewShareAPI()

	// 公开接口
	pub := r.Group("/api")
	{
		pub.POST("/user/register", userAPI.Register)
		pub.POST("/user/login", userAPI.Login)
		pub.POST("/share/access", shareAPI.Access)
		pub.GET("/share/download/:code", shareAPI.Download)
	}

	// 需要登录的接口
	auth := r.Group("/api", middleware.AuthMiddleware())
	{
		// 用户
		auth.GET("/user/info", userAPI.Info)

		// 文件管理
		auth.POST("/file/mkdir", fileAPI.Mkdir)
		auth.GET("/file/list", fileAPI.List)
		auth.GET("/file/tree", fileAPI.Tree)
		auth.PUT("/file/rename", fileAPI.Rename)
		auth.PUT("/file/move", fileAPI.Move)
		auth.DELETE("/file/:id", fileAPI.Delete)
		auth.GET("/file/download/:id", fileAPI.Download)

		// 上传
		auth.POST("/file/instant-upload", fileAPI.InstantUpload)
		auth.POST("/file/upload/simple", fileAPI.SimpleUpload)
		auth.POST("/file/upload/init", fileAPI.InitChunkUpload)
		auth.POST("/file/upload/chunk", fileAPI.UploadChunk)
		auth.GET("/file/upload/progress", fileAPI.UploadProgress)
		auth.GET("/file/upload/status", fileAPI.UploadStatus)

		// 分享
		auth.POST("/share/create", shareAPI.Create)
		auth.GET("/share/list", shareAPI.List)
		auth.DELETE("/share/:id", shareAPI.Cancel)
	}
}
