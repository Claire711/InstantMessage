package register_and_login

import (
	pb "NeauIM/pb/User"
	"context"
)

type API interface {
	// Register 注册
	Register(ctx context.Context, req *pb.RegisterReq) (*pb.RegisterResp, error)
	// Login 登录
	Login(ctx context.Context, req *pb.LoginReq) (*pb.LoginResp, error)
}

func New() API {
	return NewRegisterAndLoginLogic()
}
