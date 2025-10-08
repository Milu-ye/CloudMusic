package task

import (
	"cloud_music/common/constants"
	. "cloud_music/global"
	"cloud_music/models"
	"context"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"time"
)

func musicViewConsumeTask() {
	reader := KafkaOperators[constants.MUSIC_VIEW_TOPIC].Reader
	defer reader.Close()
	msgBuf := make([]kafka.Message, constants.BATCH_SIZE)
	viewCountBuf := make(map[string]int)
	model := &models.MusicInfo{}
	index := 0
	batchUpdateViewCount := func(buf map[string]int) error {
		return Db.Transaction(func(tx *gorm.DB) error {
			for k, v := range buf {
				tx.Model(model).Where("id = ?", k).Update("view_count", gorm.Expr("view_count + ?", v))
			}
			return nil
		})
	}

	for {
		message, err := reader.FetchMessage(context.Background())
		if err != nil {
			Logger.Error("Kafka read message error", zap.Error(err))
			continue
		}
		msgBuf[index] = message
		index++
		viewCountBuf[string(message.Value)]++
		if index >= constants.BATCH_SIZE {
			//数据库批量更新
			err = batchUpdateViewCount(viewCountBuf)
			if err != nil {
				//重试机制
				timer := time.NewTimer(constants.MAX_TIME_OUT)
				ticker := time.NewTicker(constants.RETRY_INTERVAL)
			loop:
				for {
					select {
					case <-timer.C:
						Logger.Error("Kafka update message error", zap.Error(err))
						break loop
					case <-ticker.C:
						err = batchUpdateViewCount(viewCountBuf)
						if err == nil {
							timer.Stop()
							ticker.Stop()
							break loop
						}
					}
				}
				Logger.Error("Kafka update message error", zap.Error(err))
			}
			//提交
			err = reader.CommitMessages(context.Background(), msgBuf...)
			if err != nil {
				Logger.Error("Kafka commit message error", zap.Error(err))
			}
			clear(msgBuf)
			clear(viewCountBuf)
			index = 0
		}
	}
}
