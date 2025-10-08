package music_dto

import "mime/multipart"

type MusicDTO struct {
	Title       string               `form:"title" binding:"required"`
	Source      multipart.FileHeader `form:"source" binding:"required"`
	Lyrics      multipart.FileHeader `form:"lyrics"`
	Author      string               `form:"author"`
	AuthorId    string               `form:"authorId"`
	Cover       multipart.FileHeader `form:"cover" binding:"required"` //歌曲封面
	Description string               `form:"description"`              //歌曲描述
}
