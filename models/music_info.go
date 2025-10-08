package models

type MusicInfo struct {
	BaseModel
	Title          string   `gorm:"size:32;index"`
	Source         string   //音乐的url地址，音乐存储在miniIO中
	SourceVersion  uint     `gorm:"default:0"` //歌源版本
	Lyrics         string   //歌词
	LyricsVersion  uint     `gorm:"default:0"` //歌词版本
	Author         []string `gorm:"serializer:json;type:json"`
	AuthorId       []uint   `gorm:"serializer:json;type:json"` //预留扩展
	UploaderName   string   `gorm:"size:32;index"`
	UploaderId     uint
	Cover          string //歌曲封面
	CoverVersion   uint   `gorm:"default:0"` //封面版本
	Description    string //歌曲描述
	Duration       string //音乐时长
	ViewCount      uint   `gorm:"comment:播放量;default:0"`
	SourceFileType string `gorm:"size:10"`
}

func (this *MusicInfo) TableName() string {
	return "music_info"
}
