package global

import (
	"cloud_music/common/custom"
	"github.com/bwmarrin/snowflake"
	"github.com/go-redsync/redsync/v4"
	"github.com/patrickmn/go-cache"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"time"
)

var Logger *zap.Logger
var Db *gorm.DB
var SnowFlake *snowflake.Node
var MongodbClient *mongo.Database
var RedisClient *redis.Client
var LockManager *redsync.Redsync
var Cache *cache.Cache = cache.New(cache.NoExpiration, 10*time.Minute)
var KafkaOperators map[string]*custom.KafkaOperator
