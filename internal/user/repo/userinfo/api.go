package userinfo

import (
	"context"
)

// API
type API interface {
	// SaveUserInfo 保存用户信息
	SaveUserInfo(ctx context.Context, userInfo *UserInfo) error
	// CheckUserExists 检查用户是否存在
	CheckUserExists(ctx context.Context, useInfo *UserInfo) (bool, error)
	//CheckUserIdExists 检查用户id是否存在
	CheckUserIdExists(ctx context.Context, userID uint64) (bool, error)
	// CheckUserExistsByEmail 通过邮箱检查用户是否存在
	CheckUserExistsByEmail(ctx context.Context, email string) (bool, uint64, error)
	// VerifyPassword 校验密码
	VerifyPassword(ctx context.Context, userinfo *UserInfo) (bool, error)
	// GetUserInfoByEmail 通过邮箱获取用户信息
	GetUserInfoByEmail(ctx context.Context, email string) (*UserInfo, error)
	// GetUserInfoByName 通过用户名获取用户信息
	GetUserInfoByName(ctx context.Context, userName string) (*UserInfo, error)
	// GetUserInfoByID 通过用户ID获取用户信息
	GetUserInfoByID(ctx context.Context, userID uint64) (*UserInfo, error)
	// GetUserInfoLists 获取用户信息列表
	GetUserInfoLists(ctx context.Context, filter *InfoEventFilter) ([]*UserInfo, error)
	//SaveAvatar 上传头像
	SaveAvatar(ctx context.Context, userInfo *UserInfo, file []byte) error
	// GetAvatar 获取用户头像
	GetAvatar(ctx context.Context, userID string) (string, error)
	// AddFriend 添加好友
	AddFriend(ctx context.Context, userID uint64, friendID uint64) error
	//AddFriendApplication 添加好友申请
	AddFriendApplication(ctx context.Context, useremail string, friendemail string) error
	//GetFriendApplication 获取好友申请
	GetFriendApplication(ctx context.Context, useremail string, friendemail string) (bool, error)
	//DeleteFriendApplication 删除好友申请
	DeleteFriendApplication(ctx context.Context, useremail string, friendemail string) error
}

func NewAPI() API {
	return newUserInfoRepo()
}
