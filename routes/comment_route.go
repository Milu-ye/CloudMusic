package routes

import (
	"cloud_music/controllers"
	"github.com/gin-gonic/gin"
)

func CommentRoute(e *gin.Engine) {
	controller := controllers.CommentController{}
	route := e.Group("/comment")
	{
		route.POST("/music", controller.PostMusicComment)
		route.GET("/music", controller.GetMusicComment)
		route.DELETE("/music", controller.DeleteMusicComment)
	}
}
