package userinfo

import (
	"NeauIM/entity/constent"
	"gorm.io/gorm"
	"time"
)

// UserInfo 对应数据库中的 user_info 表
type UserInfo struct {
	ID        uint           `gorm:"primaryKey"`
	UserID    uint64         `gorm:"column:user_id" json:"user_id"`
	UserName  string         `gorm:"column:user_name;type:varchar(255);not null" json:"user_name"`
	Password  string         `gorm:"column:password;type:varchar(255);not null" json:"password"`
	Email     string         `gorm:"column:email;type:varchar(255);uniqueIndex;not null" json:"email"`
	Sex       int32          `gorm:"column:sex;type:tinyint;default:0;not null" json:"sex"`
	Avatar    string         `gorm:"column:avatar;type:varchar(255);not null" json:"avatar"`
	Admin     bool           `gorm:"column:admin;type:tinyint;default:0;not null" json:"admin"`
	FriendIDs []uint64       `gorm:"-" json:"friend_ids"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type UserFriend struct {
	ID        uint           `gorm:"primaryKey"`
	UserID    uint64         `gorm:"column:user_id" json:"user_id"`
	FriendID  uint64         `gorm:"column:friend_id" json:"friend_id"`
	Status    int32          `gorm:"column:status;type:tinyint;default:0;not null" json:"status"` // 0:未添加，1:已添加，2:拉黑
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定 UserInfo 对应的表名
func (UserInfo) TableName() string {
	return "neauim.user_info"
}

// TableName 指定 UserFriend 对应的表名
func (UserFriend) TableName() string {
	return "neauim.user_friend"
}

type InfoEventFilter struct {
	UserID   uint64
	UserName string
	Email    string
	Sex      int32
	OrderBy  string
	Limit    int
}

func (f *InfoEventFilter) gormScope() func(tx *gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if f.UserID > 0 {
			tx = tx.Where("user_id = ?", f.UserID)
		}
		if f.UserName != "" {
			tx = tx.Where("user_name = ?", f.UserName)
		}
		if f.Email != "" {
			tx = tx.Where("email = ?", f.Email)
		}
		if f.Sex > 0 {
			tx = tx.Where("sex = ?", f.Sex)
		}
		if f.OrderBy != "" {
			tx = tx.Order(f.OrderBy)
		}
		if f.Limit > 0 {
			tx = tx.Limit(f.Limit)
		} else {
			tx = tx.Limit(constent.DBSelectLimit)
		}
		return tx
	}
}
