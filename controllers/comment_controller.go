package controllers

import (
	"cloud_music/common/constants"
	"cloud_music/dto/comments_dto"
	. "cloud_music/global"
	"cloud_music/models"
	"cloud_music/utils"
	"cloud_music/vo"
	"context"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
	"strconv"
	"time"
)

type CommentController struct {
}

// @Tags 评论模块
// @Summary 评论音乐
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body comments_dto.MusicCommentDTO true "评论内容"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /comment/music [post]
func (cc *CommentController) PostMusicComment(c *gin.Context) {
	dto := &comments_dto.MusicCommentDTO{}
	err := c.ShouldBind(dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	coll := MongodbClient.Collection("music_comment")

	comment := &models.Comment{
		AccountID:           utils.GetAccountIdInContext(c),
		Avatar:              utils.GetAvatarInContext(c),
		Nickname:            utils.GetNickNameInContext(c),
		Content:             dto.Content,
		LinkedID:            dto.LinkedID,
		ParentID:            dto.ParentID,
		ReplyToID:           dto.ReplyToID,
		ReplyToUser:         dto.ReplyToUser,
		ReplyToUserNickname: dto.ReplyToUserNickname,
		CreatedAt:           time.Now(),
	}
	if comment.ParentID.IsZero() {
		_, err = coll.InsertOne(context.Background(), comment)
		if err != nil {
			c.JSON(http.StatusInternalServerError, vo.Fail(constants.SERVICE_ERROR))
			return
		}
	} else {
		// 子评论不会自动设置ObjectId
		comment.ID = primitive.NewObjectID()
		// 子评论，添加到父评论的children数组中
		filter := bson.M{"_id": dto.ParentID}
		update := bson.M{
			"$push": bson.M{
				"children": comment,
			},
		}
		_, err = coll.UpdateOne(context.Background(), filter, update)
		if err != nil {
			c.JSON(http.StatusInternalServerError, vo.Fail(constants.SERVICE_ERROR))
			return
		}
	}
	c.JSON(http.StatusOK, vo.Success(nil))
}

// @Tags 评论模块
// @Summary 获取音乐评论
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param musicId query string true "音乐id"
// @Param lastId query string false "最后一条评论Id"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /comment/music [get]
func (cc *CommentController) GetMusicComment(c *gin.Context) {
	musicId := c.Query("musicId")
	lastId := c.Query("lastId")
	if musicId == "" {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	linkedId, _ := strconv.Atoi(musicId)
	filter := bson.M{"linked_id": linkedId}
	filter["is_deleted"] = false

	//游标分页
	if lastId != "" {
		objectId, err := primitive.ObjectIDFromHex(lastId)
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
			return
		}
		filter["_id"] = bson.M{"$gt": objectId}
	}

	// 设置查询选项，限制返回10条记录
	ops := options.Find()
	ops.SetLimit(10)

	comments := make([]models.Comment, 0)
	cur, err := MongodbClient.Collection("music_comment").Find(context.Background(), filter, ops)
	defer cur.Close(context.Background())
	if err != nil {
		c.JSON(http.StatusInternalServerError, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	err = cur.All(context.Background(), &comments)
	if err != nil {
		c.JSON(http.StatusInternalServerError, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	c.JSON(http.StatusOK, vo.Success(comments))
}

// @Tags 评论模块
// @Summary 删除音乐评论
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param musicId query string true "音乐id"
// @Param parentId query string false "父评论id"
// @Param commentId query string true "评论id"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /comment/music [delete]
func (cc *CommentController) DeleteMusicComment(c *gin.Context) {
	musicIdStr := c.Query("musicId")
	commentIdStr := c.Query("commentId")
	parentId := c.Query("parentId")
	objectId, err := primitive.ObjectIDFromHex(commentIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	musicId, _ := strconv.Atoi(musicIdStr)
	if musicId == 0 {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	filter := bson.M{}
	update := bson.M{}
	if parentId != "" {
		parentIdObjectId, _ := primitive.ObjectIDFromHex(parentId)
		filter["_id"] = parentIdObjectId
		filter["children._id"] = objectId
		update = bson.M{
			"$pull": bson.M{
				"children": bson.M{"_id": objectId},
			},
		}
	} else {
		filter["_id"] = objectId
		update = bson.M{
			"$set": bson.M{
				"is_deleted": true,
			},
		}
	}
	filter["linked_id"] = musicId

	_, err = MongodbClient.Collection("music_comment").UpdateOne(context.Background(), filter, update)
	c.JSON(http.StatusOK, vo.Success(nil))
}
