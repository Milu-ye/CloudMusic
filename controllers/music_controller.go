package controllers

import (
	"cloud_music/common/constants"
	"cloud_music/common/factories"
	"cloud_music/dao"
	"cloud_music/dto/comments_dto"
	"cloud_music/dto/music_dto"
	. "cloud_music/global"
	"cloud_music/models"
	"cloud_music/utils"
	"cloud_music/vo"
	"cloud_music/vo/music_vo"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-redsync/redsync/v4"
	"github.com/minio/minio-go/v7"
	"go.mongodb.org/mongo-driver/bson"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

type MusicController struct {
}

// @Tags 音乐模块
// @Summary 上传音乐信息
// @Accept mpfd
// @Produce json
// @Security ApiKeyAuth
// @Param title formData string true "音乐名称"
// @Param source formData file true "音乐文件"
// @Param lyrics formData file false "歌词LRC文件"
// @Param author formData array false "作者"
// @Param authorId formData array false "作者Id"
// @Param cover formData file true "歌曲封面"
// @Param description formData string false "歌曲描述"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 400 {object} vo.ResponseVO "失败"
// @Router /music [post]
func (m *MusicController) UploadMusic(c *gin.Context) {
	dto := &music_dto.MusicDTO{}

	if err := c.ShouldBind(&dto); err != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	client := factories.OssClientFactory.GetOssClient(factories.MINIO)
	musicId := uint(SnowFlake.Generate().Int64())
	versionStr := "v1"
	musicSource := dto.Source
	cover := dto.Cover
	lyrics := dto.Lyrics
	var durationStr, musicSourceUrl string
	if musicSource.Size > 0 {
		//校验音乐文件格式
		if !utils.IsMusicFile(musicSource.Filename) {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_FORMAT_ERROR))
			return
		}
		//上传音乐文件
		sourceFile, err := musicSource.Open()
		duration, err := utils.GetAudioDuration(sourceFile, path.Ext(musicSource.Filename))
		duration = duration / 1000000000
		durationStr = utils.FormatDurationStr(duration)
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_FORMAT_ERROR))
			return
		}
		defer sourceFile.Close()
		musicSourceUrl, err = client.Upload(factories.MUSIC_SOURCE_BUCKET, strconv.Itoa(int(musicId))+versionStr+utils.ExtractFileSuffix(musicSource.Filename), sourceFile, musicSource.Size)
		if err != nil {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
	}
	var coverUrl string
	if cover.Size > 0 {
		//校验封面文件格式
		if !utils.IsImageFile(cover.Filename) {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_FORMAT_ERROR))
			return
		}
		//上传音乐封面
		coverFile, err := cover.Open()
		defer coverFile.Close()
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
		coverUrl, err = client.Upload(factories.MUSIC_COVER_BUCKET, strconv.Itoa(int(musicId))+versionStr+utils.ExtractFileSuffix(cover.Filename), coverFile, cover.Size)
		if err != nil {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
	} else {
		coverUrl = fmt.Sprintf("%s/%s/default.png", client.GetServiceUrl(), factories.MUSIC_COVER_BUCKET)
	}
	var lyricsUrl string
	var lyricsVersion uint
	if lyrics.Size > 0 {
		//校验歌词文件
		if !utils.IsLRCFile(lyrics.Filename) {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_FORMAT_ERROR))
			return
		}
		//上传歌词
		lyricsFile, err := lyrics.Open()
		defer lyricsFile.Close()
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
		lyricsVersion++
		lyricsUrl, err = client.Upload(factories.MUSIC_LYRICS_BUCKET, strconv.Itoa(int(musicId))+versionStr+utils.ExtractFileSuffix(lyrics.Filename), lyricsFile, lyrics.Size)
		if err != nil {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
	}

	musicInfo := &models.MusicInfo{
		BaseModel: models.BaseModel{
			ID: musicId,
		},
		Title:         dto.Title,
		Description:   dto.Description,
		Source:        musicSourceUrl,
		Cover:         coverUrl,
		Author:        utils.ParseStringSlice(dto.Author),
		AuthorId:      utils.ParseIntSlice(dto.AuthorId),
		Lyrics:        lyricsUrl,
		Duration:      durationStr,
		UploaderId:    utils.GetAccountIdInContext(c),
		UploaderName:  utils.GetNickNameInContext(c),
		LyricsVersion: lyricsVersion,
		SourceVersion: 1,
		CoverVersion:  1,
	}
	if Db.Create(musicInfo).Error != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}

	//清除缓存
	RedisClient.Del(context.Background(), fmt.Sprintf("%s:%d", constants.CACHE_MUSIC_RANK_PREFIX, musicId))
	c.JSON(200, vo.Success(nil))

}

// @Tags 音乐模块
// @Summary 音乐列表
// @Accept json
// @Produce json
// @Param musicId query integer false "音乐id"
// @Param content query string false "搜索内容"
// @Param size query number false "返回大小"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 400 {object} vo.ResponseVO "失败"
// @Router /music/list [get]
func (m *MusicController) MusicList(c *gin.Context) {

	musicIdStr := c.Query("musicId")
	title := c.Query("content")
	sizeStr := c.Query("size")
	var musicId int
	var err error

	var query *gorm.DB
	if sizeStr == "" {
		query = Db.Limit(10)
	} else {
		size, err := strconv.Atoi(sizeStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
			return
		}
		query = Db.Limit(size)
	}
	if musicIdStr != "" {
		musicId, err = strconv.Atoi(musicIdStr)
		query = query.Where("id > ?", musicId)
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
			return
		}
	}
	if title != "" {
		query = query.Where("title like ?", "%"+title+"%")
	}
	musicVoList := make([]music_vo.MusicListVo, 0)
	if query.Find(&musicVoList).Error != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}

	c.JSON(http.StatusOK, vo.Success(musicVoList))
}

// @Tags 音乐模块
// @Summary 获取音乐歌词和源
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param musicId query integer true "音乐id"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 400 {object} vo.ResponseVO "失败"
// @Router /music/source_lyrics [get]
func (*MusicController) SourceAndLyrics(c *gin.Context) {
	value := c.Query("musicId")
	if value == "" {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	} else {
		musicId, err := strconv.Atoi(value)
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
			return
		}
		c.JSON(http.StatusOK, vo.Success(getSourceAndLyricsByCache(uint(musicId))))
	}
}

func getSourceAndLyricsByCache(musicId uint) *music_vo.SourceAndLyricsVo {
	cacheKey := fmt.Sprintf("%s:%d", constants.CACHE_SOURCE_AND_LYRICS, musicId)
	res := new(music_vo.SourceAndLyricsVo)
	resStr, err := RedisClient.Get(context.Background(), cacheKey).Result()
	if err == nil && resStr != "" {
		err = json.Unmarshal([]byte(resStr), res)
	} else {
		lock := LockManager.NewMutex(fmt.Sprintf("%s:%d", constants.LOCK_MUSIC_SOURCE_AND_LYRICS, musicId))
		if err = lock.TryLock(); err != nil {
			if errors.Is(err, redsync.ErrFailed) {
				// 其他线程正在处理，等待并重新尝试获取缓存
				maxWaitTime := time.After(30 * time.Second) // 最大等待时间
				ticker := time.NewTicker(100 * time.Millisecond)
				defer ticker.Stop()
			WaitLoop:
				for {
					select {
					case <-ticker.C:
						// 再次尝试获取缓存
						resStr = RedisClient.Get(context.Background(), cacheKey).String()
						if resStr != "" {
							if err = json.Unmarshal([]byte(resStr), res); err == nil {
								break WaitLoop
							}
						}
					case <-maxWaitTime:
						Logger.Warn("等待缓存生成超时", zap.Uint("musicId", musicId))
						break WaitLoop
					}
				}
			}
			res = dao.GetSourceAndLyricsById(musicId)
		} else {
			res = dao.GetSourceAndLyricsById(musicId)
			jsonStr, _ := json.Marshal(res)
			RedisClient.Set(context.Background(), cacheKey, jsonStr, constants.CACHE_SOURCE_AND_LYRICS_TTL)
			lock.Unlock()
		}
	}
	return res
}

// @Tags 音乐模块
// @Summary 删除音乐
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music [delete]
func (*MusicController) DeleteMusic(c *gin.Context) {
	var musicIds []uint
	if err := c.ShouldBind(&musicIds); err != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
	}
	uploaderIds := make([]uint, len(musicIds))
	if Db.Model(&models.MusicInfo{}).Select("uploader_id").Find(&uploaderIds, musicIds).Error != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	accountId := utils.GetAccountIdInContext(c)
	for _, v := range uploaderIds {
		if v != accountId {
			c.JSON(http.StatusForbidden, vo.Fail(constants.NO_PERMISSION))
			return
		}
	}
	if Db.Delete(&models.MusicInfo{}, musicIds).Error != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
}

// @Tags 音乐模块
// @Summary 更新音乐信息
// @Accept mpfd
// @Produce json
// @Security ApiKeyAuth
// @Param musicId query integer true "音乐id"
// @Param title formData string false "音乐名称"
// @Param source formData file false "音乐文件"
// @Param lyrics formData file false "歌词LRC文件"
// @Param author formData array false "作者"
// @Param authorId formData array false "作者Id"
// @Param cover formData file false "歌曲封面"
// @Param description formData string false "歌曲描述"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 400 {object} vo.ResponseVO "失败"
// @Router /music [put]
func (m *MusicController) UpdateMusic(c *gin.Context) {
	musicId, err := strconv.Atoi(c.Query("musicId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	dto := &music_dto.MusicDTO{}
	if err = c.ShouldBind(&dto); err != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	client := factories.OssClientFactory.GetOssClient(factories.MINIO)
	musicSource := dto.Source
	cover := dto.Cover
	lyrics := dto.Lyrics
	res := make(map[string]interface{})
	Db.Model(&models.MusicInfo{}).Select("source_version", "cover_version", "lyrics_version", "uploader_id").Where("id = ?", musicId).Take(res)
	uploaderId := res["uploader_id"]
	sourceVersion := res["source_version"].(uint)
	coverVersion := res["cover_version"].(uint)
	lyricsVersion := res["lyrics_version"].(uint)
	//校验权限
	if uploaderId != utils.GetAccountIdInContext(c) {
		c.JSON(http.StatusForbidden, vo.Fail(constants.NO_PERMISSION))
		return
	}

	var durationStr, musicSourceUrl string
	var sourceFileType string
	if musicSource.Size > 0 {
		//校验音乐文件格式
		if !utils.IsMusicFile(musicSource.Filename) {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_FORMAT_ERROR))
			return
		}
		//上传音乐文件
		sourceFile, err := musicSource.Open()
		duration, err := utils.GetAudioDuration(sourceFile, path.Ext(musicSource.Filename))
		duration = duration / 1000000000
		durationStr = utils.FormatDurationStr(duration)
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_FORMAT_ERROR))
			return
		}
		defer sourceFile.Close()
		sourceFileType = utils.ExtractFileSuffix(musicSource.Filename)
		sourceVersion++
		musicSourceUrl, err = client.Upload(factories.MUSIC_SOURCE_BUCKET, strconv.Itoa(musicId)+"v"+strconv.Itoa(int(sourceVersion))+sourceFileType, sourceFile, musicSource.Size)
		if err != nil {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
	}
	var coverUrl string
	if cover.Size > 0 {
		//校验封面文件格式
		if !utils.IsImageFile(cover.Filename) {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_FORMAT_ERROR))
			return
		}
		//上传音乐封面
		coverFile, err := cover.Open()
		defer coverFile.Close()
		coverVersion++
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
		coverUrl, err = client.Upload(factories.MUSIC_COVER_BUCKET, strconv.Itoa(musicId)+"v"+strconv.Itoa(int(coverVersion))+utils.ExtractFileSuffix(cover.Filename), coverFile, cover.Size)
		if err != nil {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
	}
	var lyricsUrl string
	if lyrics.Size > 0 {
		//校验歌词文件
		if !utils.IsLRCFile(lyrics.Filename) {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_FORMAT_ERROR))
			return
		}
		//上传歌词
		lyricsFile, err := lyrics.Open()
		defer lyricsFile.Close()
		lyricsVersion++
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
		lyricsUrl, err = client.Upload(factories.MUSIC_LYRICS_BUCKET, strconv.Itoa(musicId)+"v"+strconv.Itoa(int(lyricsVersion))+utils.ExtractFileSuffix(lyrics.Filename), lyricsFile, lyrics.Size)
		if err != nil {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
	}

	musicInfo := &models.MusicInfo{
		Title:          dto.Title,
		Description:    dto.Description,
		Source:         musicSourceUrl,
		Cover:          coverUrl,
		Author:         utils.ParseStringSlice(dto.Author),
		AuthorId:       utils.ParseIntSlice(dto.AuthorId),
		Lyrics:         lyricsUrl,
		Duration:       durationStr,
		SourceVersion:  sourceVersion,
		CoverVersion:   coverVersion,
		LyricsVersion:  lyricsVersion,
		SourceFileType: sourceFileType,
	}
	if Db.Model(&models.MusicInfo{}).Where("id = ?", musicId).Updates(musicInfo).Error != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	c.JSON(200, vo.Success(nil))
}

// @Tags 音乐模块
// @Summary 获取用户创建歌单
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param size query int false "每页大小"
// @Param playlistId query int false "结尾音乐Id"
// @Param title query string false "歌单标题"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist/account [get]
func (*MusicController) GetAccountPlaylist(c *gin.Context) {
	query := Db.Model(&models.Playlist{}).Where("account_id = ?", utils.GetAccountIdInContext(c))
	if c.Query("playlistId") != "" {
		playlistId, err := strconv.Atoi(c.Query("playlistId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		}
		query = query.Where("id > ?", playlistId)
	}
	if c.Query("size") != "" {
		size, err := strconv.Atoi(c.Query("size"))
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		}
		query = query.Limit(size)
	} else {
		query = query.Limit(10)
	}
	if c.Query("title") != "" {
		query = query.Where("title like ?", "%"+c.Query("title")+"%")
	}
	list := make([]music_vo.PlaylistVO, 0)
	err := query.Find(&list).Error
	if err != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	c.JSON(http.StatusOK, vo.Success(list))
}

// @Tags 音乐模块
// @Summary 获取公共的歌单列表
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param size query int false "每页大小"
// @Param playlistId query int false "结尾音乐Id"
// @Param title query string false "歌单标题"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist [get]
func (*MusicController) GetPublicPlaylist(c *gin.Context) {
	var query *gorm.DB
	query = Db.Model(&models.Playlist{}).Where("is_private = ? ", 0)

	if c.Query("playlistId") != "" {
		playlistId, err := strconv.Atoi(c.Query("playlistId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		}
		query = query.Where("id > ?", playlistId)
	}
	if c.Query("size") != "" {
		size, err := strconv.Atoi(c.Query("size"))
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		}
		query = query.Limit(size)
	} else {
		query = query.Limit(10)
	}
	if c.Query("title") != "" {
		query = query.Where("title like ?", "%"+c.Query("title")+"%")
	}
	list := make([]music_vo.PlaylistVO, 0)
	err := query.Find(&list).Error
	if err != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	c.JSON(http.StatusOK, vo.Success(list))
}

// @Tags 音乐模块
// @Summary 创建歌单
// @Accept mpfd
// @Produce json
// @Security ApiKeyAuth
// @Param title formData string true "标题"
// @Param introduction formData string true "描述"
// @Param cover formData file false "封面"
// @Param isPrivate formData bool true "是否私有"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist [post]
func (*MusicController) CreatePlaylist(c *gin.Context) {
	dto := &music_dto.PlaylistDTO{}
	if err := c.ShouldBind(dto); err != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	ID := uint(SnowFlake.Generate().Int64())
	client := factories.OssClientFactory.GetOssClient(factories.MINIO)
	var coverUrl string
	if dto.Cover.Size > 0 {
		file, err := dto.Cover.Open()
		defer file.Close()
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_OPEN_ERROR))
			return
		}
		if !utils.IsImageFile(dto.Cover.Filename) {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_FORMAT_ERROR))
		}
		coverUrl, err = client.Upload(factories.PLAYLIST_COVER_BUCKET, strconv.Itoa(int(ID))+"v1"+utils.ExtractFileSuffix(dto.Cover.Filename), file, dto.Cover.Size)
		if err != nil {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.UPLOAD_ERROR))
			return
		}
	} else {
		coverUrl = fmt.Sprintf("%s/%s/default.png", client.GetServiceUrl(), factories.PLAYLIST_COVER_BUCKET)
	}

	playlist := &models.Playlist{
		AccountName:  utils.GetNickNameInContext(c),
		AccountID:    utils.GetAccountIdInContext(c),
		Cover:        coverUrl,
		CoverVersion: 1,
		Introduction: dto.Introduction,
		IsPrivate:    dto.IsPrivate,
		Title:        dto.Title,
	}

	if err := Db.Create(playlist).Error; err != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	c.JSON(http.StatusOK, vo.Success(nil))

}

// @Tags 音乐模块
// @Summary 更新歌单
// @Accept mpfd
// @Produce json
// @Security ApiKeyAuth
// @Param playlistId query number true "歌单id"
// @Param title formData string false "标题"
// @Param introduction formData string false "描述"
// @Param cover formData file false "封面"
// @Param isPrivate formData bool false "是否私有"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist [put]
func (m *MusicController) UpdatePlaylist(c *gin.Context) {
	playlistId := c.Query("playlistId")
	dto := &music_dto.PlaylistDTO{}
	if err := c.ShouldBind(dto); err != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	//获取版本号和拥有者id
	res := make(map[string]interface{})
	err := Db.Model(&models.Playlist{}).Select("cover_version", "account_id").Where("id = ?", playlistId).Take(res).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.PLAYLIST_NOT_EXIST))
		} else {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		}
		return
	}
	if res["account_id"] != utils.GetAccountIdInContext(c) {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.NO_PERMISSION))
		return
	}
	var coverUrl string
	coverVersion := res["cover_version"].(uint)
	if dto.Cover.Size > 0 {
		client := factories.OssClientFactory.GetOssClient(factories.MINIO)
		file, err := dto.Cover.Open()
		defer file.Close()
		if err != nil {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_OPEN_ERROR))
			return
		}
		if !utils.IsImageFile(dto.Cover.Filename) {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.FILE_FORMAT_ERROR))
			return
		}
		//更新版本号
		coverVersion++
		coverUrl, err = client.Upload(factories.PLAYLIST_COVER_BUCKET, playlistId+"v"+strconv.Itoa(int(coverVersion))+utils.ExtractFileSuffix(dto.Cover.Filename), file, dto.Cover.Size)
		if err != nil {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.UPLOAD_ERROR))
			return
		}

	}
	Db.Model(&models.Playlist{}).Where("id = ?", playlistId).Updates(models.Playlist{
		Title:        dto.Title,
		Introduction: dto.Introduction,
		IsPrivate:    dto.IsPrivate,
		Cover:        coverUrl,
		CoverVersion: coverVersion,
	})
	c.JSON(http.StatusOK, vo.Success(nil))
}

// @Tags 音乐模块
// @Summary 删除
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param playlistIds body object true "歌单id"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist [delete]
func (m *MusicController) DeletePlaylist(c *gin.Context) {
	var playlistIds []uint
	if c.ShouldBind(&playlistIds) != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	accountIds := make([]uint, len(playlistIds))
	if err := Db.Model(&models.Playlist{}).Select("account_id").Find(&accountIds, &playlistIds).Error; err != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	nowAccountId := utils.GetAccountIdInContext(c)
	for _, v := range accountIds {
		if v != nowAccountId {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.NO_PERMISSION))
			return
		}
	}

	if Db.Delete(&models.Playlist{}, playlistIds).Error != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	c.JSON(http.StatusOK, vo.Success(nil))
}

// @Tags 音乐模块
// @Summary 歌单详情最上方的描述
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param playlistId query number true "歌单id"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist/detail [get]
func (m *MusicController) GetPlayListDetail(c *gin.Context) {
	playlistId := c.Query("playlistId")
	detailVo := &music_vo.PlayListDetailVo{}
	if err := Db.Model(&models.Playlist{}).Take(detailVo, playlistId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadRequest, vo.Fail(constants.PLAYLIST_NOT_EXIST))
		} else {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		}
		return
	}
	c.JSON(http.StatusOK, vo.Success(detailVo))
}

// @Tags 音乐模块
// @Summary 收藏音乐到歌单
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param playlistId query number true "歌单id"
// @Param musicIds body object true "音乐id"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist/songs [post]
func (m *MusicController) AddSongsToPlaylist(c *gin.Context) {
	var playlistId uint
	if c.Query("playlistId") == "" {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	} else {
		id, _ := strconv.Atoi(c.Query("playlistId"))
		playlistId = uint(id)
	}

	musicIds := make([]uint, 0)
	if c.ShouldBind(&musicIds) != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	//校验权限
	var accountId uint
	Db.Model(&models.Playlist{}).Select("account_id").Take(&accountId)
	if accountId != utils.GetAccountIdInContext(c) {
		c.JSON(http.StatusForbidden, vo.Fail(constants.NO_PERMISSION))
		return
	}

	record := make([]map[string]interface{}, len(musicIds))
	for i, v := range musicIds {
		record[i] = map[string]any{
			"playlist_id":   playlistId,
			"music_info_id": v,
		}
	}

	if err := Db.Table("playlist_music").Create(record).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.SONG_EXISTS_IN_PLAYLIST))
		} else {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		}
		return
	}
	Db.Model(&models.Playlist{}).Where("id = ?", playlistId).Update("music_count", gorm.Expr("music_count + ?", len(musicIds)))
	c.JSON(http.StatusOK, vo.Success(nil))
}

// @Tags 音乐模块
// @Summary 获取歌单中的音乐
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param playlistId query number true "歌单id"
// @Param musicId query object false "音乐id"
// @Param size query number false "分页大小"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist/songs [get]
func (m *MusicController) GetSongsInPlaylist(c *gin.Context) {
	var playlistId uint
	if c.Query("playlistId") == "" {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	} else {
		id, _ := strconv.Atoi(c.Query("playlistId"))
		playlistId = uint(id)
	}
	playlist := &models.Playlist{
		BaseModel: models.BaseModel{
			ID: playlistId,
		},
	}
	query := Db.Select("is_private", "account_id").Preload("MusicList")
	if c.Query("musicId") == "" {
		query = query.Where("id > ?", c.Query("musicId"))
	}
	if c.Query("size") != "" {
		size, _ := strconv.Atoi(c.Query("size"))
		query = query.Limit(size)
	} else {
		query = query.Limit(constants.DEFAULT_PAGE_SIZE)
	}
	query.Take(playlist)
	if playlist.IsPrivate && playlist.AccountID != utils.GetAccountIdInContext(c) {
		c.JSON(http.StatusForbidden, vo.Fail(constants.NO_PERMISSION))
		return
	}
	voList := make([]music_vo.MusicListVo, 0)
	for _, v := range playlist.MusicList {
		voList = append(voList, music_vo.MusicListVo{
			ID:       v.ID,
			Title:    v.Title,
			Author:   v.Author,
			Cover:    v.Cover,
			Duration: v.Duration,
		})
	}
	c.JSON(http.StatusOK, vo.Success(voList))
}

// @Tags 音乐模块
// @Summary 删除歌单音乐
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param playlistId query number true "歌单id"
// @Param musicIds body object true "音乐id"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist/songs [delete]
func (*MusicController) DelSongsInPlaylist(c *gin.Context) {
	var playlistId uint
	if c.Query("playlistId") == "" {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	} else {
		id, _ := strconv.Atoi(c.Query("playlistId"))
		playlistId = uint(id)
	}

	musicIds := make([]uint, 0)
	if c.ShouldBind(&musicIds) != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	//校验权限
	var accountId uint
	Db.Model(&models.Playlist{}).Select("account_id").Take(&accountId)
	if accountId != utils.GetAccountIdInContext(c) {
		c.JSON(http.StatusForbidden, vo.Fail(constants.NO_PERMISSION))
		return
	}

	if Db.Table("playlist_music").Where("playlist_id = ? and music_info_id in ?", playlistId, musicIds).Delete(nil).Error != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	c.JSON(http.StatusOK, vo.Success(nil))
}

// @Tags 音乐模块
// @Summary 收藏歌单
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param playlistId query number true "歌单id"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist/favorite [post]
func (m *MusicController) AddFavoritePlaylist(c *gin.Context) {
	var playlistId uint
	if c.Query("playlistId") == "" {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	} else {
		id, _ := strconv.Atoi(c.Query("playlistId"))
		playlistId = uint(id)
	}
	if err := Db.Table("account_favorite_playlist").Create(map[string]any{
		"account_id":  utils.GetAccountIdInContext(c),
		"playlist_id": playlistId,
	}).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.FAVORITE_PLAYLIST_EXISTS))
		} else {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		}
		return
	}
	c.JSON(http.StatusOK, vo.Success(nil))
}

// @Tags 音乐模块
// @Summary 取消收藏歌单
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param playlistId query number true "歌单id"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist/favorite [delete]
func (m *MusicController) DelFavoritePlaylist(c *gin.Context) {
	var playlistId uint
	if c.Query("playlistId") == "" {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	} else {
		id, _ := strconv.Atoi(c.Query("playlistId"))
		playlistId = uint(id)
	}
	if err := Db.Table("account_favorite_playlist").
		Where("account_id = ? and playlist_id = ?", utils.GetAccountIdInContext(c), playlistId).
		Delete(nil).Error; err != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	c.JSON(http.StatusOK, vo.Success(nil))
}

// @Tags 音乐模块
// @Summary 获取收藏歌单
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/playlist/favorite [get]
func (*MusicController) GetFavoritePlaylist(c *gin.Context) {
	list := make([]music_vo.PlaylistVO, 0)

	if err := Db.Model(&models.Playlist{}).Where("id in (?)", Db.Table("account_favorite_playlist").
		Where("account_id = ?", utils.GetAccountIdInContext(c)).Select("playlist_id")).
		Find(&list).Error; err != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	c.JSON(http.StatusOK, vo.Success(list))
}

// @Tags 音乐模块
// @Summary 获取周音乐排行榜
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/weeklyRanking [get]
func (m *MusicController) GetWeeklyRanking(c *gin.Context) {
	musicIds := RedisClient.ZRevRange(context.Background(), constants.WEEKLY_RANKING, 0, 9).Val()
	keys := make([]string, len(musicIds))
	for i, v := range musicIds {
		keys[i] = constants.CACHE_MUSIC_RANK_PREFIX + ":" + v
	}
	if len(musicIds) != 0 {
		c.JSON(http.StatusOK, vo.Success(getMusicListByCache(utils.FromStringSliceToUintSlice(musicIds))))
		return
	}
	c.JSON(http.StatusOK, vo.Success([]any{}))
}

// @Tags 音乐模块
// @Summary 获取周音乐排行榜
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/monthlyRanking [get]
func (m *MusicController) GetMonthlyRanking(c *gin.Context) {
	musicIds := RedisClient.ZRevRange(context.Background(), constants.MONTHLY_RANKING, 0, 9).Val()
	keys := make([]string, len(musicIds))
	for i, v := range musicIds {
		keys[i] = constants.CACHE_MUSIC_RANK_PREFIX + ":" + v
	}
	if len(musicIds) != 0 {
		c.JSON(http.StatusOK, vo.Success(getMusicListByCache(utils.FromStringSliceToUintSlice(musicIds))))
		return
	}
	c.JSON(http.StatusOK, vo.Success([]any{}))
}

// @Tags 音乐模块
// @Summary 下载音乐
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param musicId query string true "音乐id"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/download [get]
func (m *MusicController) DownloadMusic(c *gin.Context) {
	musicId := c.Query("musicId")
	if musicId == "" {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	res := models.MusicInfo{}
	if err := Db.Model(&res).Where("id = ?", musicId).Select("source_version", "title", "source_file_type").Take(&res).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.MUSIC_NOT_EXIST))
			return
		}
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	client := factories.OssClientFactory.GetOssClient(factories.MINIO)
	objectName := musicId + "v" + strconv.Itoa(int(res.SourceVersion)) + res.SourceFileType
	stream, err := client.Download(factories.MUSIC_SOURCE_BUCKET, objectName)
	if err != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}

	// 设置响应头
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", "attachment; filename="+url.PathEscape(res.Title)+res.SourceFileType)

	// 将文件流写入响应
	_, err = c.Writer.Write(stream)
	if err != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	c.JSON(http.StatusOK, vo.Success(nil))

}

// 1.先从缓存中获取音乐列表
// 2.缓存不存在则从数据库查并加入缓存
// (根据id匹配获取)
func getMusicListByCache(musicIds []uint) []music_vo.MusicListVo {
	var (
		keys       = make([]string, len(musicIds))
		res        = make([]music_vo.MusicListVo, len(musicIds))
		reviewList = make([]uint, 0)
		reviewKeys = make([]string, 0)
		reviewLoc  = make(map[uint]int)
	)
	for i, v := range musicIds {
		keys[i] = constants.CACHE_MUSIC_RANK_PREFIX + ":" + strconv.Itoa(int(v))
	}

	for i, v := range RedisClient.MGet(context.Background(), keys...).Val() {
		if v == nil {
			reviewList = append(reviewList, musicIds[i])
			reviewKeys = append(reviewKeys, keys[i])
			reviewLoc[musicIds[i]] = i
			continue
		}
		_ = json.Unmarshal([]byte(v.(string)), &res[i])
	}
	//无缓存
	if len(reviewList) > 0 {
		lock := LockManager.NewMutex(constants.LOCK_MUSIC_WEEK_RANK)
		if err := lock.TryLock(); err != nil {
			// 未获取到锁，说明已有线程在查询数据库回写缓存
			if errors.Is(err, redsync.ErrFailed) {
				for {
					//休眠0.1s
					time.Sleep(time.Millisecond * 50)
					//判断缓存是否全部命中
					keyCount := RedisClient.Exists(context.Background(), reviewKeys...).Val()
					if keyCount == int64(len(reviewKeys)) {
						break
					}
				}
				//重新映射回结果集
				for _, v := range RedisClient.MGet(context.Background(), reviewKeys...).Val() {
					t := &music_vo.MusicListVo{}
					_ = json.Unmarshal([]byte(v.(string)), t)
					res[reviewLoc[t.ID]] = *t
				}
			} else {
				Logger.Error(err.Error())
			}
		} else {
			//获取到锁，回查数据库
			reviewRes := dao.GetMusicListByIds[uint](reviewList)
			t := make(map[string]any)
			for i, v := range reviewRes {
				jsonStr, _ := json.Marshal(v)
				t[reviewKeys[i]] = jsonStr
			}
			RedisClient.MSet(context.Background(), t)
			lock.Unlock()
			//重新映射回结果集
			for _, v := range reviewRes {
				res[reviewLoc[v.ID]] = v
			}
		}
	}
	return res
}

func (m *MusicController) PostMusicComment(c *gin.Context) {
	dto := &comments_dto.MusicCommentDTO{}
	err := c.ShouldBind(dto)
	if err != nil {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}
	coll := MongodbClient.Collection("music_comment")

	comment := &models.Comment{
		AccountID: utils.GetAccountIdInContext(c),
		Avatar:    utils.GetAvatarInContext(c),
		Nickname:  utils.GetNickNameInContext(c),
		Content:   dto.Content,
		LinkedID:  dto.LinkedID,
		ParentID:  dto.ParentID,
		ReplyToID: dto.ReplyToID,
		CreatedAt: time.Now(),
	}
	if comment.ParentID.IsZero() {
		_, err = coll.InsertOne(context.Background(), comment)
		if err != nil {
			c.JSON(http.StatusInternalServerError, vo.Fail(constants.SERVICE_ERROR))
			return
		}
	} else {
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
}

// @Tags 音乐模块
// @Summary 下载音乐(支持断点续传)
// @Accept json
// @Produce octet-stream
// @Security ApiKeyAuth
// @Param musicId query string true "音乐id"
// @Param Range header string false "范围请求头，格式: bytes=0-1023"
// @Success 200 {object} vo.ResponseVO "成功"
// @Failure 500 {object} vo.ResponseVO "错误"
// @Router /music/download/v2 [get]
func (m *MusicController) DownloadSliceMusic(c *gin.Context) {
	musicId := c.Query("musicId")
	if musicId == "" {
		c.JSON(http.StatusBadRequest, vo.Fail(constants.PARAM_ERROR))
		return
	}

	// 查询音乐信息
	res := models.MusicInfo{}
	if err := Db.Model(&res).Where("id = ?", musicId).Select("source_version", "title", "source_file_type").Take(&res).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusBadGateway, vo.Fail(constants.MUSIC_NOT_EXIST))
			return
		}
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}

	bucketName := factories.MUSIC_SOURCE_BUCKET
	objectName := musicId + "v" + strconv.Itoa(int(res.SourceVersion)) + res.SourceFileType

	// 获取MinIO客户端
	client := factories.OssClientFactory.GetOssClient(factories.MINIO)
	minioClient := client.GetRawClient().(*minio.Client)

	// 获取对象信息
	objectInfo, err := minioClient.StatObject(context.Background(), bucketName, objectName, minio.StatObjectOptions{})
	if err != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	// 处理断点续传
	rangeHeader := c.GetHeader("Range")
	var start, end int64
	contentLength := objectInfo.Size
	start = 0
	end = objectInfo.Size - 1

	if rangeHeader != "" {
		// 解析Range头部，格式为 "bytes=start-end"
		if strings.HasPrefix(rangeHeader, "bytes=") {
			rangeValue := strings.TrimPrefix(rangeHeader, "bytes=")
			if strings.Contains(rangeValue, "-") {
				parts := strings.Split(rangeValue, "-")
				if parts[0] != "" {
					start, _ = strconv.ParseInt(parts[0], 10, 64)
				}
				if parts[1] != "" {
					end, _ = strconv.ParseInt(parts[1], 10, 64)
				} else {
					end = objectInfo.Size - 1
				}
				// 验证范围有效性
				if start >= objectInfo.Size || end >= objectInfo.Size || start > end {
					c.Header("Content-Range", fmt.Sprintf("bytes */%d", objectInfo.Size))
					c.Status(http.StatusRequestedRangeNotSatisfiable)
					return
				}
			}
		}

		contentLength = end - start + 1
		c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, objectInfo.Size))
		c.Status(http.StatusPartialContent)
	} else {
		c.Status(http.StatusOK)
	}

	// 设置通用响应头
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Accept-Ranges", "bytes")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Length", strconv.FormatInt(contentLength, 10))
	c.Header("Content-Disposition", "attachment; filename="+url.PathEscape(res.Title)+res.SourceFileType)

	// 下载指定范围的对象
	opts := minio.GetObjectOptions{}
	if rangeHeader != "" {
		opts.SetRange(start, end)
	}

	object, err := minioClient.GetObject(context.Background(), bucketName, objectName, opts)
	if err != nil {
		c.JSON(http.StatusBadGateway, vo.Fail(constants.SERVICE_ERROR))
		return
	}
	defer object.Close()

	// 流式传输数据到客户端
	_, err = io.Copy(c.Writer, object)
	if err != nil {
		// 这里不要返回JSON错误，因为可能已经开始传输数据
		Logger.Error("下载音乐时发生错误", zap.Error(err))
		return
	}
}
