package utils

import (
	"cloud_music/common/server_error"
	"cloud_music/dto/account_dto"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"time"
)

func HashPassword(password string) (string, error) {
	fromPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(fromPassword), err
}

func CheckPasswordHash(password, hashPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))
	return err == nil
}

func GenAccessToken(accountId uint, nickname string, avatar string, expire int, secretKey string) (string, error) {
	claims := &account_dto.Claims{
		accountId,
		nickname,
		avatar,
		jwt.StandardClaims{
			Issuer:    "music",
			Subject:   "login",
			ExpiresAt: time.Now().Add(time.Duration(expire) * time.Second).Unix(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}
func GenToken(claims jwt.Claims, secretKey string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

func ParseToken(tokenString string, secretKey string) (*account_dto.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &account_dto.Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*account_dto.Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, server_error.JwtExpireError
}

func SetAccountIdInContext(c *gin.Context, accountId uint) {
	c.Set("account_id", accountId)
}
func SetNickNameInContext(c *gin.Context, nickName string) {
	c.Set("nickname", nickName)
}
func SetAvatarInContext(c *gin.Context, avatar string) {
	c.Set("avatar", avatar)
}

func GetAccountIdInContext(c *gin.Context) uint {

	value, exists := c.Get("account_id")

	if !exists {
		return 0
	}
	return value.(uint)
}

func GetAvatarInContext(c *gin.Context) string {
	value, exists := c.Get("avatar")
	if !exists {
		return ""
	}
	return value.(string)
}

func GetNickNameInContext(c *gin.Context) string {

	value, exists := c.Get("nickname")

	if !exists {
		return ""
	}
	return value.(string)
}
