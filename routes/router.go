package routes

import (
	"cloud_music/middlewares"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetUpRouter() *gin.Engine {
	r := gin.Default()
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.Use(middlewares.VerifyMiddleware())
	AccountRoute(r)
	MusicRoute(r)
	StatisticRoute(r)
	CommentRoute(r)
	return r
}
