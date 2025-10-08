package models

import (
	"cloud_music/global"
	"gorm.io/gorm"
	"time"
)

type BaseModel struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// BeforeCreate 会在创建记录前调用
func (base *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if base.ID == 0 {
		base.ID = uint(global.SnowFlake.Generate().Int64())
	}
	return nil
}
