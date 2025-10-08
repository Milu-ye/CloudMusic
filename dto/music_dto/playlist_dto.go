package music_dto

import "mime/multipart"

type PlaylistDTO struct {
	Title        string               `form:"title"`
	Cover        multipart.FileHeader `form:"cover" `
	Introduction string               `form:"introduction"`
	IsPrivate    bool                 `form:"isPrivate"`
}
