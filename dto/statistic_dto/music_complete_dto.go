package statistic_dto

type MusicCompleteDTO struct {
	MusicId    uint   `json:"music_id"`
	AccountId  uint   `json:"account_id"`
	PlayTime   int64  `json:"play_time"`
	Duration   int64  `json:"duration"`
	IP         string `json:"ip"`
	TimeStamp  uint   `json:"timestamp"`
	IsFavorite bool   `json:"is_favorite"`
}
