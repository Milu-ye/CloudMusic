package account_dto

import (
	"cloud_music/models"
	"mime/multipart"
)

type AccountUpdateDTO struct {
	Nickname  string               `form:"nickname"`
	Avatar    multipart.FileHeader `form:"avatar"`
	Sex       models.Sex           `form:"sex"`
	Signature string               `form:"signature"`
}
