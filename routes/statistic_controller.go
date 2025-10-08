package routes

import (
	"cloud_music/controllers"
	"github.com/gin-gonic/gin"
)

func StatisticRoute(e *gin.Engine) {

	controller := controllers.StatisticController{}
	r := e.Group("/statistic")
	{
		r.POST("/playComplete", controller.MusicCompleteRateStatistic())
	}

}
