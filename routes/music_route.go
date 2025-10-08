package routes

import (
	"cloud_music/controllers"
	"cloud_music/middlewares"
	"github.com/gin-gonic/gin"
)

func MusicRoute(e *gin.Engine) {
	musicController := &controllers.MusicController{}
	route := e.Group("/music")
	{
		route.POST("", musicController.UploadMusic)
		route.GET("/list", musicController.MusicList)
		route.GET("source_lyrics", middlewares.MusicStatisticsMiddleWare(), musicController.SourceAndLyrics)
		route.DELETE("", musicController.DeleteMusic)
		route.GET("download", musicController.DownloadMusic)
		route.PUT("", musicController.UpdateMusic)
		route.POST("/playlist", musicController.CreatePlaylist)
		route.GET("/playlist/account", musicController.GetAccountPlaylist)
		route.GET("/playlist", musicController.GetPublicPlaylist)
		route.GET("/playlist/detail", musicController.GetPlayListDetail)
		route.PUT("/playlist", musicController.UpdatePlaylist)
		route.DELETE("/playlist", musicController.DeletePlaylist)
		route.POST("/playlist/songs", musicController.AddSongsToPlaylist)
		route.GET("/playlist/songs", musicController.GetSongsInPlaylist)
		route.DELETE("/playlist/songs", musicController.DelSongsInPlaylist)
		route.POST("/playlist/favorite", musicController.AddFavoritePlaylist)
		route.DELETE("/playlist/favorite", musicController.DelFavoritePlaylist)
		route.GET("/playlist/favorite", musicController.GetFavoritePlaylist)
		route.GET("/weeklyRanking", musicController.GetWeeklyRanking)
		route.GET("/monthlyRanking", musicController.GetMonthlyRanking)
		route.GET("/download/v2", musicController.DownloadSliceMusic)
	}
}
