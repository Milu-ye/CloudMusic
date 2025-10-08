package middlewares

import (
	"cloud_music/common/constants"
	. "cloud_music/common/custom"
	"cloud_music/config"
	"cloud_music/utils"
	"cloud_music/vo"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

func VerifyMiddleware() gin.HandlerFunc {
	whiteList := []interface{}{
		"/account/login",
		"/account/register",
		"/account/checkPhone",
		"/music/list",
		"/account/refresh",
	}

	whiteSet := NewHashSet(whiteList...)

	return func(c *gin.Context) {

		if whiteSet.Contains(c.Request.URL.Path) {
			c.Next()
			return
		}
		token := c.GetHeader("Authorization")
		if token == "" {
			fmt.Println(c.Request.URL.Path)
			c.JSON(http.StatusGone, vo.Fail(constants.NOT_LOGIN))
			c.Abort()
			return
		}
		claims, err := utils.ParseToken(token, config.Config.Jwt.SecretKey)
		if err != nil {
			c.JSON(http.StatusGone, vo.Fail(constants.INVALID_TOKEN))
			c.Abort()
			return
		}
		utils.SetAccountIdInContext(c, claims.AccountId)
		utils.SetNickNameInContext(c, claims.Nickname)
		utils.SetAvatarInContext(c, claims.Avatar)
		c.Next()
	}
}
