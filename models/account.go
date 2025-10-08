package models

// 账号类型
type AccountType int

type Sex int

const (
	Man Sex = iota
	Woman
)

const (
	//普通用户
	Plain AccountType = iota
	//VIP用户
	Vip
	//管理员用户
	Admin
)

type Account struct {
	BaseModel
	AccountType      AccountType
	Avatar           string
	Nickname         string `gorm:"size:25;Index"`
	Sex              Sex    //性别
	Phone            string `gorm:"size:32;uniqueIndex"` // 手机号作为登录账号
	Password         string `gorm:"size:64"`
	Signature        string
	Follower         int        //粉丝数
	Following        int        //关注数
	FavoritePlaylist []Playlist `gorm:"many2many:account_favorite_playlist"`
	CreatedPlaylist  []Playlist
}

func (a *Account) TableName() string {
	return "account_dto"
}
