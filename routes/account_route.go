package routes

import (
	"cloud_music/controllers"
	"github.com/gin-gonic/gin"
)

func AccountRoute(e *gin.Engine) {
	controller := controllers.AccountController{}
	accountRoute := e.Group("/account")
	{
		accountRoute.POST("/register", controller.Register)
		accountRoute.POST("/login", controller.Login)
		accountRoute.GET("/refresh", controller.RefreshToken)
		accountRoute.PUT("", controller.UpdateAccount)
		accountRoute.PUT("/changePassword", controller.ChangePassword)
		accountRoute.GET("/checkPhone", controller.CheckPhoneIsExists)
		accountRoute.GET("", controller.GetAccountInfo)
	}

}
