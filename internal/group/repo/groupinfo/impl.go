package groupinfo

import (
	log "NeauIM/pkg/log"
	"NeauIM/pkg/mysql"
	"NeauIM/pkg/redis"
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type groupInfoRepo struct {
	db     *gorm.DB
	client *redis.Client
}

func newGroupInfoRepo() *groupInfoRepo {
	return &groupInfoRepo{
		db:     mysql.Instance(),
		client: redis.Instance(),
	}
}

// SaveGroupInfo 保存群信息
func (g *groupInfoRepo) SaveGroupInfo(ctx context.Context, groupInfo *GroupInfo) error {
	err := g.db.Model(&GroupInfo{}).Create(groupInfo).Error
	if err != nil {
		log.Sugar.Errorf("SaveGroupInfo 保存失败: %v", err)
		return err
	}
	return nil
}

// GetGroupInfoByID 通过群ID获取群信息
func (g *groupInfoRepo) GetGroupInfoByID(ctx context.Context, groupID uint64) (*GroupInfo, error) {
	var groupInfo *GroupInfo
	err := g.db.Model(&GroupInfo{}).Where("group_id = ?", groupID).First(&groupInfo).Error
	if err != nil {
		log.Sugar.Errorf("GetGroupInfoByID 获取失败: %v", err)
		return nil, err
	}
	groupMembersInfo, err := g.getGroupMemberList(ctx, groupID)
	if err != nil {
		log.Sugar.Errorf("GetGroupInfoByID 获取失败: %v", err)
		return nil, err
	}

	// 获取群成员ID列表
	var memberIDs []uint64
	for _, member := range groupMembersInfo {
		memberIDs = append(memberIDs, member.UserID)
	}

	//获取群管理员ID列表
	var adminIDs []uint64
	for _, member := range groupMembersInfo {
		if member.Role == 1 {
			adminIDs = append(adminIDs, member.UserID)
		}
	}
	groupInfo.MembersIDs = memberIDs
	groupInfo.AdminsIDs = adminIDs
	return groupInfo, nil
}

// AddGroupApplication 添加群申请
func (g *groupInfoRepo) AddGroupApplication(ctx context.Context, groupID uint64, userID uint64) error {
	key := fmt.Sprintf("group_application:%d:%d", groupID, userID)
	err := g.client.Rdb.Set(ctx, key, "true", 3*24*time.Hour).Err()
	if err != nil {
		log.Sugar.Errorf("AddGroupApplication 添加失败: %v", err)
		return err
	}
	return nil
}

// GetGroupApplication 获取群申请
func (g *groupInfoRepo) GetGroupApplication(ctx context.Context, groupID uint64, userID uint64) (bool, error) {
	key := fmt.Sprintf("group_application:%d:%d", groupID, userID)
	result, err := g.client.Rdb.Get(ctx, key).Result()
	if err == g.client.Nil {
		return false, nil
	}
	if err != nil {
		log.Sugar.Errorf("GetGroupApplication 获取失败: %v", err)
		return false, err
	}
	return result == "true", nil
}

// DeleteGroupApplication 删除群申请
func (g *groupInfoRepo) DeleteGroupApplication(ctx context.Context, groupID uint64, userID uint64) error {
	key := fmt.Sprintf("group_application:%d:%d", groupID, userID)
	err := g.client.Rdb.Del(ctx, key).Err()
	if err != nil {
		log.Sugar.Errorf("DeleteGroupApplication 删除失败: %v", err)
		return err
	}
	return nil
}

// HandleJoinGroupApplication 处理加入群申请
func (g *groupInfoRepo) HandleJoinGroupApplication(ctx context.Context, groupID uint64, userID uint64, result uint64) error {
	if result == 1 {
		err := g.addGroupMember(ctx, groupID, userID)
		if err != nil {
			log.Sugar.Errorf("HandleJoinGroupApplication 处理失败: %v", err)
			return err
		}
	}
	err := g.DeleteGroupApplication(ctx, groupID, userID)
	if err != nil {
		log.Sugar.Errorf("HandleJoinGroupApplication 处理失败: %v", err)
		return err
	}

	return nil
}

// addGroupMember 添加群成员
func (g *groupInfoRepo) addGroupMember(ctx context.Context, groupID uint64, userID uint64) error {
	_ = ctx
	err := g.db.Model(&GroupMember{}).Create(&GroupMember{
		GroupID: groupID,
		UserID:  userID,
	}).Error
	if err != nil {
		log.Sugar.Errorf("AddGroupMember 添加失败: %v", err)
		return err
	}
	return nil
}

// deleteGroupMember 删除群成员
func (g *groupInfoRepo) deleteGroupMember(ctx context.Context, groupID uint64, userID uint64) error {
	_ = ctx
	err := g.db.Model(&GroupMember{}).Where("group_id = ? and user_id = ?", groupID, userID).Delete(&GroupMember{}).Error
	if err != nil {
		log.Sugar.Errorf("DeleteGroupMember 删除失败: %v", err)
		return err
	}
	return nil
}

// getGroupMemberList 获取群成员列表
func (g *groupInfoRepo) getGroupMemberList(ctx context.Context, groupID uint64) ([]*GroupMember, error) {
	_ = ctx
	var groupMembers []*GroupMember
	err := g.db.Model(&GroupMember{}).Where("group_id = ?", groupID).Find(&groupMembers).Error
	if err != nil {
		log.Sugar.Errorf("getGroupMemberList 获取失败: %v", err)
		return nil, err
	}

	return groupMembers, nil
}

// CheckIsGroupOwnerOrAdmin 检查是否为群主或管理员  1:群主 2:管理员 0:普通成员或不在群中
func (g *groupInfoRepo) CheckIsGroupOwnerOrAdminById(ctx context.Context, groupID uint64, userID uint64) (int32, error) {
	groupInfo, err := g.GetGroupInfoByID(ctx, groupID)
	if err != nil {
		log.Sugar.Errorf("CheckIsGroupOwnerOrAdmin 检查失败: %v", err)
		return 0, err
	}
	if groupInfo.OwnerID == userID {
		return 1, nil
	}
	for _, adminID := range groupInfo.AdminsIDs {
		if adminID == userID {
			return 2, nil
		}
	}
	return 0, nil
}

// CheckIsGroupMemberById 检查是否为群成员
func (g *groupInfoRepo) CheckIsGroupMemberById(ctx context.Context, groupID uint64, userID uint64) (bool, error) {
	return g.checkIsGroupMemberById(ctx, groupID, userID)
}

//checkIsGroupMemberById 检查是否为群成员
func (g *groupInfoRepo) checkIsGroupMemberById(ctx context.Context, groupID uint64, userID uint64) (bool, error) {
	_ = ctx
	var groupMember *GroupMember
	err := g.db.Model(&GroupMember{}).Where("group_id = ? and user_id = ?", groupID, userID).First(&groupMember).Error
	if err != nil {
		return false, err
	}
	if groupMember.UserID == userID {
		return true, nil
	} 
	return false, nil
}
// modifyGroupMemberRole 修改群成员角色
func (g *groupInfoRepo) modifyGroupMemberRole(ctx context.Context, groupID uint64, userID uint64, role int32) error {
	_ = ctx
	err := g.db.Model(&GroupMember{}).Where("group_id = ? and user_id = ?", groupID, userID).Update("role", role).Error
	if err != nil {
		log.Sugar.Errorf("modifyGroupMemberRole 设置失败: %v", err)
		return err
	}
	return nil
}

// SetGroupMemberRole 设置群成员角色
func (g *groupInfoRepo) SetGroupMemberRole(ctx context.Context, groupID uint64, userID uint64, role int32) error {
	err := g.modifyGroupMemberRole(ctx, groupID, userID, role)
	if err != nil {
		log.Sugar.Errorf("SetGroupMemberRole 设置失败: %v", err)
		return err
	}
	return nil
}

// AddGroupMember 添加群成员
func (g *groupInfoRepo) AddGroupMember(ctx context.Context, groupID uint64, userID uint64) error {
	return g.addGroupMember(ctx, groupID, userID)
}

func (g *groupInfoRepo) DeleteGroupMember(ctx context.Context, groupID uint64, userID uint64) error {
	return g.deleteGroupMember(ctx, groupID, userID)
}
