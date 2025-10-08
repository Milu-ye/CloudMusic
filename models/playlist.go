package models

type Playlist struct {
	BaseModel
	Title        string      `gorm:"size:32"`
	Cover        string      `gorm:"comment:封面"`
	CoverVersion uint        `gorm:"default:0"`
	Introduction string      `gorm:"comment:简介"`
	MusicCount   uint        `gorm:"comment:歌曲数"`
	AccountName  string      `gorm:"size:32"`
	AccountID    uint        `gorm:"comment:关联的账户ID;index"`
	IsPrivate    bool        `gorm:"comment:是否个人私有;index"`
	ViewCount    uint        `gorm:"comment:播放量;default:0"`
	MusicList    []MusicInfo `gorm:"many2many:playlist_music;"`
}

func (pl *Playlist) TableName() string {
	return "playlist"
}
