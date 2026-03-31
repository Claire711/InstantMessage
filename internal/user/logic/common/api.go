package common

import (
	"NeauIM/internal/user/repo/userinfo"
	pb "NeauIM/pb/User"
	"context"
)

type API interface {
	// SaveUserInfo 保存用户信息
	SaveUserInfo(ctx context.Context, userInfo *userinfo.UserInfo) error
	// CheckUserExists 检查用户是否存在
	CheckUserExists(ctx context.Context, userInfo *userinfo.UserInfo) (bool, error)
	// CheckUserExistsByEmail 检查用户是否存在（通过邮箱）
	CheckUserExistsByEmail(ctx context.Context, email string) (bool, uint64, error)
	// GetUserInfo 获取用户信息
	GetUserInfo(ctx context.Context, req *pb.GetUserInfoReq) (*pb.GetUserInfoResp, error)
}
