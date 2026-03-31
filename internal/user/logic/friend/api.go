package friend

import (
	"NeauIM/internal/user/logic/common"
	"NeauIM/internal/user/repo/userinfo"
	pb "NeauIM/pb/User"
	"context"
)

type API interface {
	//GetFriendList 获取好友列表
	GetFriendList(ctx context.Context, req *pb.GetUserInfoReq) (*pb.GetFriendListResp, error)
	//AddFriendApplication 添加好友申请
	AddFriendApplication(ctx context.Context, req *pb.AddFriendApplicationReq) (*pb.AddFriendApplicationResp, error)
	//HandleFriendApplication 处理好友申请
	HandleFriendApplication(ctx context.Context, req *pb.HandleFriendApplicationReq) (*pb.HandleFriendApplicationResp, error)
	//CheckIsFriend 检查是否是好友
	CheckIsFriend(ctx context.Context, req *pb.CheckIsFriendReq) (*pb.CheckIsFriendResp, error)

}

func New() API {
	return &impl{
		userCommonAPI: common.New(),
		userInfoRepo:  userinfo.NewAPI(),
	}
}
