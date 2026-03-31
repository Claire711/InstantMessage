package groupinfo

import (
	"context"
)

type API interface {
	// SaveGroupInfo 保存群信息
	SaveGroupInfo(ctx context.Context, groupInfo *GroupInfo) error
	// GetGroupInfoByID 通过群ID获取群信息
	GetGroupInfoByID(ctx context.Context, groupID uint64) (*GroupInfo, error)
	// AddGroupApplication 添加群申请
	AddGroupApplication(ctx context.Context, groupID uint64, userID uint64) error
	// GetGroupApplication 获取群申请
	GetGroupApplication(ctx context.Context, groupID uint64, userID uint64) (bool, error)
	// DeleteGroupApplication 删除群申请
	DeleteGroupApplication(ctx context.Context, groupID uint64, userID uint64) error
	// HandleJoinGroupApplication 处理加入群申请
	HandleJoinGroupApplication(ctx context.Context, groupID uint64, userID uint64, result uint64) error
	// CheckIsGroupOwnerOrAdmin 检查是否为群主或管理员
	CheckIsGroupOwnerOrAdminById(ctx context.Context, groupID uint64, userID uint64) (int32, error)
	// CheckIsGroupMember 检查是否为群成员
	CheckIsGroupMemberById(ctx context.Context, groupID uint64, userID uint64) (bool, error)
	// SetGroupMemberRole 设置群成员角色
	SetGroupMemberRole(ctx context.Context, groupID uint64, userID uint64, role int32) error
	// AddGroupMember 添加群成员
	AddGroupMember(ctx context.Context, groupID uint64, userID uint64) error
	// DeleteGroupMember 删除群成员
	DeleteGroupMember(ctx context.Context, groupID uint64, userID uint64) error
}

func NewAPI() API {
	return newGroupInfoRepo()
}