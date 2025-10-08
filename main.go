package main

import (
	"cloud_music/common/factories"
	"cloud_music/common/task"
	"cloud_music/config"
	_ "cloud_music/docs"
	"cloud_music/global"
	"cloud_music/routes"
)

// @title cloud_music_api
// @version 1.0
// @description 网易云音乐文档
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	defer global.Logger.Sync()
	//初始化配置信息
	config.InitConfig()
	//初始化oss工厂
	factories.InitOssFactory()
	task.StartTask()
	r := routes.SetUpRouter()
	r.Run(":" + config.Config.Server.Port)

}
