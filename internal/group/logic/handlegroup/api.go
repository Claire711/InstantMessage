package handlegroup

import (
	"context"
	pb "NeauIM/pb/Group"
)

type API interface {
	// JoinGroupApplication 加入群申请
	JoinGroupApplication(ctx context.Context, req *pb.JoinGroupApplicationReq) (*pb.JoinGroupApplicationResp, error)
	// HandleJoinGroupApplication 处理加入群申请
	HandleJoinGroupApplication(ctx context.Context, req *pb.HandleJoinGroupApplicationReq) (*pb.HandleJoinGroupApplicationResp, error)
	// InviteUserToGroup 邀请用户加入群
	InviteUserToGroup(ctx context.Context, req *pb.InviteUserToGroupReq) (*pb.InviteUserToGroupResp, error)
	// HandleInviteUserToGroup 处理群邀请
	HandleInviteUserToGroup(ctx context.Context, req *pb.HandleInviteUserToGroupReq) (*pb.HandleInviteUserToGroupResp, error)
	// RemoveUserFromGroup 移除群成员
	RemoveUserFromGroup(ctx context.Context, req *pb.RemoveUserFromGroupReq) (*pb.RemoveUserFromGroupResp, error)
}

func New() API {
	return newHandleGroupLogic()
}