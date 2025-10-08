package account_dto

import (
	"cloud_music/models"
	"mime/multipart"
)

type RegisterDTO struct {
	Nickname  string               `form:"nickname"`
	Phone     string               `form:"phone"` // 手机号作为登录账号
	Password  string               `form:"password"`
	Avatar    multipart.FileHeader `form:"avatar"`
	Sex       models.Sex           `form:"sex"`
	Signature string               `form:"signature"`
}
