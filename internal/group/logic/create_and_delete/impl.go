package create_and_delete

import (
	"NeauIM/internal/group/repo/groupinfo"
	pb "NeauIM/pb/Group"
	"NeauIM/pb/common"
	"NeauIM/pkg/utils"
	"context"
	"strconv"
)

type CreateAndDeleteLogic struct {
	groupInfoRepo groupinfo.API
}

func newCreateAndDeleteLogic() *CreateAndDeleteLogic {
	return &CreateAndDeleteLogic{
		groupInfoRepo: groupinfo.NewAPI(),
	}
}

// CreateGroup 创建群
func (c *CreateAndDeleteLogic) CreateGroup(ctx context.Context, req *pb.CreateGroupReq) (*pb.CreateGroupResp, error) {
	resp := &pb.CreateGroupResp{
		Status: common.StatusCode_STATUS_GROUP_ERROR,
		Message: "创建群失败",
	}
	membersIDs := make([]uint64, 1)
	membersIDs[0] = req.OwnerId
	groupIDStr := utils.GenerateRandomDigits(8)
	groupID, err := strconv.ParseUint(groupIDStr, 10, 64)
	if err != nil {
		return resp, err
	}
	err = c.groupInfoRepo.SaveGroupInfo(ctx, &groupinfo.GroupInfo{
		GroupID:    groupID,
		GroupName:  req.GroupName,
		OwnerID:    req.OwnerId,
		Avatar:     req.Avatar,
		MembersIDs: membersIDs,
	})
	if err != nil {
		return resp, err
	}
	resp.Status = common.StatusCode_STATUS_OK
	resp.Message = "创建群成功"
	return resp, nil
}

// GetGroupInfo 获取群信息
func (c *CreateAndDeleteLogic) GetGroupInfo(ctx context.Context, req *pb.GetGroupInfoReq) (*pb.GetGroupInfoResp, error) {
	resp := &pb.GetGroupInfoResp{
		Status: common.StatusCode_STATUS_GROUP_ERROR,
		Message: "获取群信息失败",
	}
	groupInfo, err := c.groupInfoRepo.GetGroupInfoByID(ctx, req.GroupId)
	if err != nil {
		return resp, err
	}
	resp.Status = common.StatusCode_STATUS_OK
	resp.Message = "获取群信息成功"
	resp.GroupInfo = &pb.GroupInfo{
		GroupName: groupInfo.GroupName,
		OwnerId: groupInfo.OwnerID,
		Avatar: groupInfo.Avatar,
		Notice: groupInfo.Notice,
	}
	resp.AdminIds = groupInfo.AdminsIDs
	resp.MemberIds = groupInfo.MembersIDs
	return resp, nil
}

