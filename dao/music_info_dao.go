package dao

import (
	. "cloud_music/global"
	"cloud_music/models"
	"cloud_music/vo/music_vo"
)

func GetMusicListByIds[T string | uint](musicIds []T) []music_vo.MusicListVo {
	list := make([]music_vo.MusicListVo, 0)
	if Db.Model(&models.MusicInfo{}).Find(&list, musicIds).Error != nil {
		return nil
	}
	return list
}

func GetSourceAndLyricsById(musicId uint) *music_vo.SourceAndLyricsVo {
	sourceAndLyrics := &music_vo.SourceAndLyricsVo{}
	Db.Model(&models.MusicInfo{}).Take(sourceAndLyrics, musicId)
	return sourceAndLyrics
}
