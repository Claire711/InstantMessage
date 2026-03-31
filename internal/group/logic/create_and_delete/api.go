package create_and_delete

import (
	pb "NeauIM/pb/Group"
	"context"
)

type API interface {
	// CreateGroup 创建群
	CreateGroup(ctx context.Context, req *pb.CreateGroupReq) (*pb.CreateGroupResp, error)
	// GetGroupInfo 获取群信息
	GetGroupInfo(ctx context.Context, req *pb.GetGroupInfoReq) (*pb.GetGroupInfoResp, error)
}

func New() API {
	return newCreateAndDeleteLogic()
}