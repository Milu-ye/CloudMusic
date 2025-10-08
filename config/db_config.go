package config

import (
	"cloud_music/global"
	"cloud_music/models"
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

func initDB() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", Config.Database.User,
		Config.Database.Password,
		Config.Database.Host,
		Config.Database.Port,
		Config.Database.Db)
	var logLevel logger.LogLevel
	if Config.Server.Profile == "dev" {
		logLevel = logger.Info
	} else {
		logLevel = logger.Warn
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		TranslateError: true,
		Logger: logger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), logger.Config{
			SlowThreshold:             time.Second * 5,
			LogLevel:                  logLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		}),
	})
	if err != nil {
		fmt.Fprintf(logFile, "Cannot connect to database: %v\n", err)
	}
	sql, _ := db.DB()
	sql.SetMaxIdleConns(Config.Database.IdleConnections)
	sql.SetMaxOpenConns(Config.Database.MaxConnections)
	sql.SetConnMaxLifetime(time.Duration(Config.Database.MaxLifetime) * time.Second)
	modelsList := []interface{}{
		&models.Account{},
		&models.MusicInfo{},
		&models.Playlist{},
	}
	global.Db = db
	if err = db.AutoMigrate(modelsList...); err != nil {
		fmt.Fprintf(logFile, "Cannot migrate database: %v\n", err)
	}
}
