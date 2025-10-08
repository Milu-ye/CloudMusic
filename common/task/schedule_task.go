package task

import (
	"cloud_music/common/constants"
	. "cloud_music/global"
	"context"
	"github.com/robfig/cron/v3"
)

func ScheduleTask() {
	c := cron.New()
	c.AddFunc("0 0 * * 1", clearWeeklyRank)
	c.AddFunc("0 0 1 * *", clearMonthlyRank)
	c.Start()
	defer c.Stop()
}

// 清除周排行
func clearWeeklyRank() {
	RedisClient.Del(context.Background(), constants.WEEKLY_RANKING)
}

// 清除月排行
func clearMonthlyRank() {
	RedisClient.Del(context.Background(), constants.MONTHLY_RANKING)
}
