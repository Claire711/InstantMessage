package avatar

import (
	pb "NeauIM/pb/User"
	"context"
)

type API interface {
	//UploadAvatar 上传头像
	UploadAvatar(ctx context.Context, req *pb.UploadAvatarReq) (*pb.UploadAvatarResp, error)
	//GetUserAvatar 获取用户头像
	GetUserAvatar(ctx context.Context, req *pb.GetUserAvatarReq) (*pb.GetUserAvatarResp, error)
}

func New() API {
	return NewAvatarLogic()
}
