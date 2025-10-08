package comments_dto

import "go.mongodb.org/mongo-driver/bson/primitive"

type MusicCommentDTO struct {
	Content             string             `json:"content"`
	LinkedID            uint               `bson:"linked_id" json:"linkedId"`
	ParentID            primitive.ObjectID `bson:"parent_id,omitempty" json:"parentID"`                  // 父评论ID（用于嵌套）
	ReplyToID           primitive.ObjectID `bson:"reply_to_id,omitempty" json:"replyToID,omitempty"`     // 回复的评论ID
	ReplyToUser         uint               `bson:"reply_to_user,omitempty" json:"replyToUser,omitempty"` // 被回复用户ID
	ReplyToUserNickname string             `bson:"reply_to_user_nickname,omitempty" json:"replyToUserNickname,omitempty"`
}
