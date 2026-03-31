package handlegroup

import (
	"NeauIM/internal/group/repo/groupinfo"
	pb "NeauIM/pb/Group"
	pbCommon "NeauIM/pb/common"
	"context"
)

type HandleGroupLogic struct {
	groupInfoRepo groupinfo.API
}


func newHandleGroupLogic() *HandleGroupLogic {
	return &HandleGroupLogic{
		groupInfoRepo: groupinfo.NewAPI(),
	}
}

// JoinGroupApplication 加入群申请
func (h *HandleGroupLogic) JoinGroupApplication(ctx context.Context, req *pb.JoinGroupApplicationReq) (*pb.JoinGroupApplicationResp, error) {
	resp := &pb.JoinGroupApplicationResp{
		Status:  pbCommon.StatusCode_STATUS_GROUP_ERROR,
		Message: "发送加入群申请失败",
	}
	err := h.groupInfoRepo.AddGroupApplication(ctx, req.GroupId, req.UserId)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "发送加入群申请失败"
		return resp, err
	}
	resp.Status = pbCommon.StatusCode_STATUS_OK
	resp.Message = "发送加入群申请成功"
	return resp, nil

}

// HandleJoinGroupApplication 处理加入群申请
func (h *HandleGroupLogic) HandleJoinGroupApplication(ctx context.Context, req *pb.HandleJoinGroupApplicationReq) (*pb.HandleJoinGroupApplicationResp, error) {
	resp := &pb.HandleJoinGroupApplicationResp{
		Status:  pbCommon.StatusCode_STATUS_GROUP_ERROR,
		Message: "处理加入群申请失败",
	}

	// 判断是否是群主或管理员
	role, err := h.groupInfoRepo.CheckIsGroupOwnerOrAdminById(ctx, req.GroupId, req.ToId)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "检查是否为群主或管理员失败"
		return resp, err
	}
	if role != 1 && role != 2 {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "您没有权限处理加入群申请"
		return resp, nil
	}

	// 检查redis中是否存在群申请
	ok, err := h.groupInfoRepo.GetGroupApplication(ctx, req.GroupId, req.ToId)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "检查群申请失败"
		return resp, err
	}
	if !ok {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "群申请不存在"
		return resp, nil
	}

	err = h.groupInfoRepo.HandleJoinGroupApplication(ctx, req.GroupId, req.ToId, req.Result)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "处理加入群申请失败"
		return resp, err
	}
	resp.Status = pbCommon.StatusCode_STATUS_OK
	resp.Message = "处理加入群申请成功"
	return resp, nil
}

// InviteUserToGroup 邀请用户加入群
func (h *HandleGroupLogic) InviteUserToGroup(ctx context.Context, req *pb.InviteUserToGroupReq) (*pb.InviteUserToGroupResp, error) {
	resp := &pb.InviteUserToGroupResp{
		Status:  pbCommon.StatusCode_STATUS_GROUP_ERROR,
		Message: "邀请用户加入群失败",
	}

	// 判断发起者是否是群主或管理员
	role, err := h.groupInfoRepo.CheckIsGroupOwnerOrAdminById(ctx, req.GroupId, req.ToId)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "检查是否为群主或管理员失败"
		return resp, err
	}
	if role != 1 && role != 2 {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "您没有权限邀请用户加入群"
		return resp, nil
	}

	// 判断被邀请者是否是群成员
	isMember, err := h.groupInfoRepo.CheckIsGroupMemberById(ctx, req.GroupId, req.ToId)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "检查是否为群成员失败"
		return resp, err
	}
	if isMember {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "该用户已经是群成员了"
		return resp, nil
	}
	
	//存储邀请到redis中
	err = h.groupInfoRepo.AddGroupApplication(ctx, req.GroupId, req.ToId)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "存储邀请到redis中失败"
		return resp, err
	}

	resp.Status = pbCommon.StatusCode_STATUS_OK
	resp.Message = "邀请用户加入群成功"
	return resp, nil
}

// HandleInviteUserToGroup 处理群邀请
func (h *HandleGroupLogic) HandleInviteUserToGroup(ctx context.Context, req *pb.HandleInviteUserToGroupReq) (*pb.HandleInviteUserToGroupResp, error) {
	resp := &pb.HandleInviteUserToGroupResp{
		Status:  pbCommon.StatusCode_STATUS_GROUP_ERROR,
		Message: "处理加入群邀请失败",
	}
	exist, err := h.groupInfoRepo.GetGroupApplication(ctx, req.GroupId, req.ToId) 
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "检查群申请失败"
		return resp, err
	}
	if !exist {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "群申请不存在"
		return resp, nil
	}

	err = h.groupInfoRepo.HandleJoinGroupApplication(ctx, req.GroupId, req.ToId, req.Result)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "处理加入群邀请失败"
		return resp, err
	}
	resp.Status = pbCommon.StatusCode_STATUS_OK
	resp.Message = "处理加入群邀请成功"
	return resp, nil
}

// RemoveUserFromGroup 移除群成员
func (h *HandleGroupLogic) RemoveUserFromGroup(ctx context.Context, req *pb.RemoveUserFromGroupReq) (*pb.RemoveUserFromGroupResp, error) {
	resp := &pb.RemoveUserFromGroupResp {
		Status: pbCommon.StatusCode_STATUS_GROUP_ERROR,
		Message: "移除群成员失败",
	}
	
	// 判断发起者是否是群主或管理员
	role, err := h.groupInfoRepo.CheckIsGroupOwnerOrAdminById(ctx, req.GroupId, req.FromId)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "检查是否为群主或管理员失败"
		return resp, err
	}
	if role != 1 && role != 2 {
		resp.Message = "您没有权限移除群成员"
		return resp, nil
	}

	// 判断被移除者是否是群成员
	isMember, err := h.groupInfoRepo.CheckIsGroupMemberById(ctx, req.GroupId, req.ToId)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "检查是否为群成员失败"
		return resp, err
	}
	if !isMember {
		resp.Message = "该用户已经不是群成员了"
		return resp, nil
	}

	// 判断被移除者是否是群主或管理员
	t_role, err := h.groupInfoRepo.CheckIsGroupOwnerOrAdminById(ctx, req.GroupId, req.ToId)
	if err != nil {
		resp.Status = pbCommon.StatusCode_STATUS_GROUP_ERROR
		resp.Message = "检查是否为群主或管理员失败"
		return resp, err
	}
	//被移除方是群主
	if t_role == 1  {
		resp.Message = "群主不能被移除"
		return resp , nil
	}
	//被移除方是管理员	
	if t_role == 2 {
		//发起者是群主
		if role == 1 {
			err := h.groupInfoRepo.DeleteGroupMember(ctx, req.GroupId, req.ToId)
			if err != nil {
				return resp, err 
			}
			resp.Status = pbCommon.StatusCode_STATUS_OK
			resp.Message = "移除成功"
			return resp, nil
		}
		//发起者是管理员
		if role == 2 {
			resp.Message = "您没有权限移除管理员"
			return resp, nil
		}
	}
	//被移除方是普通成员
	if t_role == 0 {
		err := h.groupInfoRepo.DeleteGroupMember(ctx, req.GroupId, req.ToId)
		if err != nil {
			return resp, err
		}
	}
	return resp, nil
}