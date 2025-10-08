package middlewares

import (
	"cloud_music/common/constants"
	. "cloud_music/global"
	"context"
	"github.com/gin-gonic/gin"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"time"
)

// 统计音乐播放量
func MusicStatisticsMiddleWare() gin.HandlerFunc {
	writer := KafkaOperators[constants.MUSIC_VIEW_TOPIC].Writer
	return func(c *gin.Context) {
		//排行榜计数
		timeout, cancelFunc := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelFunc()
		RedisClient.ZIncrBy(timeout, constants.WEEKLY_RANKING, 1, c.Query("musicId"))
		RedisClient.ZIncrBy(timeout, constants.MONTHLY_RANKING, 1, c.Query("musicId"))
		err := writer.WriteMessages(context.Background(), kafka.Message{
			Value: []byte(c.Query("musicId")),
		})
		if err != nil {
			Logger.Error("Kafka send message error", zap.Error(err))
		}
		c.Next()
	}
}
