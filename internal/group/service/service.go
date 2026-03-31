package service

import (
	CreateAndDeleteLogic "NeauIM/internal/group/logic/create_and_delete"
	HandleGroupLogic "NeauIM/internal/group/logic/handlegroup"
	pb "NeauIM/pb/Group"
	"context"
)

type Service struct {
	pb.UnimplementedGroupServiceServer
	createAndDeleteAPI CreateAndDeleteLogic.API
	handleGroupAPI     HandleGroupLogic.API
}

func NewService() *Service {
	return &Service{
		createAndDeleteAPI: CreateAndDeleteLogic.New(),
		handleGroupAPI:     HandleGroupLogic.New(),
	}
}

func (s *Service) mustEmbedUnimplementedGroupServiceServer() {}

// CreateGroup 创建群
func (s *Service) CreateGroup(ctx context.Context, req *pb.CreateGroupReq) (*pb.CreateGroupResp, error) {
	return s.createAndDeleteAPI.CreateGroup(ctx, req)
}

// GetGroupInfo 获取群信息
func (s *Service) GetGroupInfo(ctx context.Context, req *pb.GetGroupInfoReq) (*pb.GetGroupInfoResp, error) {
	return s.createAndDeleteAPI.GetGroupInfo(ctx, req)
}

// JoinGroupApplication 加入群申请
func (s *Service) JoinGroupApplication(ctx context.Context, req *pb.JoinGroupApplicationReq) (*pb.JoinGroupApplicationResp, error) {
	return s.handleGroupAPI.JoinGroupApplication(ctx, req)
}

// HandleJoinGroupApplication 处理加入群申请
func (s *Service) HandleJoinGroupApplication(ctx context.Context, req *pb.HandleJoinGroupApplicationReq) (*pb.HandleJoinGroupApplicationResp, error) {
	return s.handleGroupAPI.HandleJoinGroupApplication(ctx, req)
}

// InviteUserToGroup 邀请用户加入群
func (s *Service) InviteUserToGroup(ctx context.Context, req *pb.InviteUserToGroupReq) (*pb.InviteUserToGroupResp, error) {
	return s.handleGroupAPI.InviteUserToGroup(ctx, req)
}

// HandleInviteUserToGroup 处理群邀请
func (s *Service) HandleInviteUserToGroup(ctx context.Context, req *pb.HandleInviteUserToGroupReq) (*pb.HandleInviteUserToGroupResp, error) {
	return s.handleGroupAPI.HandleInviteUserToGroup(ctx, req)
}

// RemoveUserFromGroup 移除群成员
func (s *Service) RemoveUserFromGroup(ctx context.Context, req *pb.RemoveUserFromGroupReq) (*pb.RemoveUserFromGroupResp, error) {
	return s.handleGroupAPI.RemoveUserFromGroup(ctx, req)
}

