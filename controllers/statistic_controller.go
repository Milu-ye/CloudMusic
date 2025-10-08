package controllers

import (
	"cloud_music/common/constants"
	"cloud_music/dto/statistic_dto"
	. "cloud_music/global"
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type StatisticController struct {
}

// @Tags 音乐模块
// @Summary 获取音乐歌词和源
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param musicCompleteDTO body statistic_dto.MusicCompleteDTO true "完播率计算对象"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 400 {object} vo.ResponseVO "失败"
// @Router /statistic/playComplete [get]
func (sc *StatisticController) MusicCompleteRateStatistic() gin.HandlerFunc {
	messageList := make([]kafka.Message, 100)
	writer := KafkaOperators[constants.MUSIC_COMPLETE_RATE_TOPIC].Writer
	var index int
	return func(c *gin.Context) {
		dto := statistic_dto.MusicCompleteDTO{}
		err := c.ShouldBind(&dto)
		if err != nil {
			Logger.Error("music complete param error", zap.Error(err))
			return
		}
		jsonBytes, err := json.Marshal(dto)
		if err != nil {
			Logger.Error("music complete json error", zap.Error(err))
			return
		}
		messageList[index] = kafka.Message{
			Value: jsonBytes,
		}
		index++
		if index >= 100 {
			_ = writer.WriteMessages(context.Background(), messageList...)
			index = 0
		}

	}
}
