package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// 评论结构体
type Comment struct {
	ID                  primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Content             string             `bson:"content" json:"content"`       // 评论内容
	AccountID           uint               `bson:"account_id" json:"account_id"` // 用户ID
	Nickname            string             `bson:"nickname" json:"nickname"`     // 用户名
	Avatar              string             `bson:"avatar" json:"avatar"`
	LinkedID            uint               `bson:"linked_id" json:"linked_id"`                             // 音乐ID
	ParentID            primitive.ObjectID `bson:"parent_id,omitempty" json:"parent_id,omitempty"`         // 父评论ID（用于嵌套）
	ReplyToID           primitive.ObjectID `bson:"reply_to_id,omitempty" json:"reply_to_id,omitempty"`     // 回复的评论ID
	ReplyToUser         uint               `bson:"reply_to_user,omitempty" json:"reply_to_user,omitempty"` // 被回复用户ID
	ReplyToUserNickname string             `bson:"reply_to_user_nickname,omitempty" json:"reply_to_user_nickname,omitempty"`
	LikeCount           int                `bson:"like_count" json:"like_count"`                 // 点赞数
	DislikeCount        int                `bson:"dislike_count" json:"dislike_count"`           // 点踩数
	IsDeleted           bool               `bson:"is_deleted" json:"is_deleted"`                 // 是否删除
	CreatedAt           time.Time          `bson:"created_at" json:"created_at"`                 // 创建时间
	Children            []Comment          `bson:"children,omitempty" json:"children,omitempty"` // 子评论（嵌套）
}
