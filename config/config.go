package config

import (
	"github.com/spf13/viper"
	"log"
	"os"
)

type AppConfig struct {
	Server struct {
		Name    string `mapstructure:"name"`
		Port    string `mapstructure:"port"`
		Profile string `mapstructure:"profile"`
		NodeId  int64  `mapstructure:"node_id"`
	}
	Database struct {
		Host            string `mapstructure:"host"`
		Port            string `mapstructure:"port"`
		User            string `mapstructure:"user"`
		Password        string `mapstructure:"password"`
		Db              string `mapstructure:"db"`
		IdleConnections int    `mapstructure:"idle_connections"`
		MaxConnections  int    `mapstructure:"max_connections"`
		MaxLifetime     int    `mapstructure:"max_lifetime"`
	}
	Redis struct {
		Host              string `mapstructure:"host"`
		Port              string `mapstructure:"port"`
		Password          string `mapstructure:"password"`
		Db                int    `mapstructure:"db"`
		ConnectionTimeout int    `mapstructure:"connection_timeout"`
	}
	Mongodb struct {
		Uri            string `mapstructure:"uri"`
		ConnectTimeout int    `mapstructure:"connect_timeout"`
		Db             string `mapstructure:"db"`
	}
	Kafka struct {
		Async     bool     `mapstructure:"async"`
		Addresses []string `mapstructure:"address"`
	}
	Oss struct {
		Aliyun Oss
		Minio  Oss
	}
	Log struct {
		Output string `mapstructure:"output"`
	}
	Jwt struct {
		SecretKey     string `mapstructure:"secret_key"`
		Expire        int    `mapstructure:"expire"`
		RefreshExpire int    `mapstructure:"refresh_expire"`
	}
}

type Oss struct {
	Enable          bool   `mapstructure:"enable"`
	Endpoint        string `mapstructure:"endpoint"`
	AccessKeyId     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	UseSsl          bool   `mapstructure:"use_ssl"`
}

var Config *AppConfig

var logFile *os.File

func InitConfig() {
	viper.AddConfigPath("./config")
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	err := viper.ReadInConfig()
	if err != nil {
		log.Fatalf("Error reading config,error: %v", err)
	}
	Config = &AppConfig{}
	if err = viper.Unmarshal(Config); err != nil {
		log.Fatalf("unable to decode into struct, %v", err)
	}
	logFile, err = os.OpenFile(Config.Log.Output, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	//初始化数据库
	initDB()
	//初始化logger
	initLogger()
	//初始化雪花生成器
	initSnowFlake()
	//初始化redis客户端
	initRedis()
	//初始化redis分布式锁
	initRedSync()
	//初始化Kafka客户端
	initKafka()
	//初始化MongoDb客户端
	initMongodb()

}
