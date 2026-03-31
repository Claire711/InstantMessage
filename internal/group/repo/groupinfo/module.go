package groupinfo

import (
	"time"

	"gorm.io/gorm"
)

type GroupInfo struct {
	ID         uint           `gorm:"primaryKey"`
	GroupID    uint64         `gorm:"column:group_id" json:"group_id"`
	GroupName  string         `gorm:"column:group_name;type:varchar(255);not null" json:"group_name"`
	OwnerID    uint64         `gorm:"column:owner_id;type:bigint;not null" json:"owner_id"` //群主id
	Avatar     string         `gorm:"column:avatar;type:varchar(255);not null" json:"avatar"`
	Notice     string         `gorm:"column:notice;type:varchar(255);not null" json:"notice"`
	MembersIDs []uint64       `gorm:"-" json:"Members_ids"`
	AdminsIDs  []uint64       `gorm:"-" json:"Admins_ids"`
	CreatedAt  time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

type GroupMember struct {
	ID        uint           `gorm:"primaryKey"`
	GroupID   uint64         `gorm:"column:group_id" json:"group_id"`
	UserID    uint64         `gorm:"column:user_id" json:"user_id"`
	Role      int32          `gorm:"column:role;type:tinyint;default:0;not null" json:"role"` // 0:普通成员,1:管理员,2:群主
	Mute      bool           `gorm:"column:mute;type:tinyint;default:0;not null" json:"mute"` // 禁言 :0:否,1:是
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (GroupInfo) TableName() string {
	return "neauim.group_info"
}

func (GroupMember) TableName() string {
	return "neauim.group_member"
}
