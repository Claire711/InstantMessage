package verifycode

import (
	pb "NeauIM/pb/User"
	"context"
)

type API interface {
	// GetVerifyCode 获取验证码
	GetVerifyCode(ctx context.Context, req *pb.GetVerifyCodeReq) (*pb.GetVerifyCodeResp, error)
	// GetLockTime 获取锁的时间
	GetLockTime(ctx context.Context, req *pb.GetVerifyCodeReq) (*pb.GetLockTImeResp, error)
}

func New() API {
	return NewVerifyCodeLogic()
}
