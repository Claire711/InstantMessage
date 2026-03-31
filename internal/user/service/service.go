package service

import (
	avatarLogic "NeauIM/internal/user/logic/avatar"
	userloginregisterLogic "NeauIM/internal/user/logic/register_and_login"
	verifyCodeLogic "NeauIM/internal/user/logic/verifycode"
	friendLogic "NeauIM/internal/user/logic/friend"
	commonLogic "NeauIM/internal/user/logic/common"
	pb "NeauIM/pb/User"
	"context"
)

type Service struct {
	pb.UnimplementedUserServiceServer
	avatarAPI        avatarLogic.API
	verifyAPI        verifyCodeLogic.API
	registerLoginAPI userloginregisterLogic.API
	friendAPI        friendLogic.API
	commonAPI        commonLogic.API
}

func NewService() *Service {
	return &Service{
		avatarAPI:        avatarLogic.New(),
		verifyAPI:        verifyCodeLogic.New(),
		registerLoginAPI: userloginregisterLogic.New(),
		friendAPI:        friendLogic.New(),
		commonAPI:        commonLogic.New(),
	}
}

func (s *Service) mustEmbedUnimplementedUserServiceServer() {
	// 必须嵌入 UnimplementedUserServiceServer
	// 这里可以不做任何操作，只是为了满足接口要求
}

// UploadAvatar 上传头像
func (s *Service) UploadAvatar(ctx context.Context, req *pb.UploadAvatarReq) (*pb.UploadAvatarResp, error) {
	return s.avatarAPI.UploadAvatar(ctx, req)
}

// GetUserAvatar 获取用户头像
func (s *Service) GetUserAvatar(ctx context.Context, req *pb.GetUserAvatarReq) (*pb.GetUserAvatarResp, error) {
	return s.avatarAPI.GetUserAvatar(ctx, req)
}

// GetVerifyCode 获取验证码
func (s *Service) GetVerifyCode(ctx context.Context, req *pb.GetVerifyCodeReq) (*pb.GetVerifyCodeResp, error) {
	return s.verifyAPI.GetVerifyCode(ctx, req)
}

// GetLockTime 获取锁的时间
func (s *Service) GetLockTime(ctx context.Context, req *pb.GetVerifyCodeReq) (*pb.GetLockTImeResp, error) {
	return s.verifyAPI.GetLockTime(ctx, req)
}

// Register 注册
func (s *Service) Register(ctx context.Context, req *pb.RegisterReq) (*pb.RegisterResp, error) {
	return s.registerLoginAPI.Register(ctx, req)
}

// Login 登录
func (s *Service) Login(ctx context.Context, req *pb.LoginReq) (*pb.LoginResp, error) {
	return s.registerLoginAPI.Login(ctx, req)
}

//AddFriendApplication 添加好友申请
func (s *Service) AddFriendApplication(ctx context.Context, req *pb.AddFriendApplicationReq) (*pb.AddFriendApplicationResp, error) {
	return s.friendAPI.AddFriendApplication(ctx, req)
}

//HandleFriendApplication 处理好友申请
func (s *Service) HandleFriendApplication(ctx context.Context, req *pb.HandleFriendApplicationReq) (*pb.HandleFriendApplicationResp, error) {
	return s.friendAPI.HandleFriendApplication(ctx, req)
}

//GetFriendList 获取好友列表
func (s *Service) GetFriendList(ctx context.Context, req *pb.GetUserInfoReq) (*pb.GetFriendListResp, error) {
	return s.friendAPI.GetFriendList(ctx, req)
}

//CheckIsFriend 检查是否是好友
func (s *Service) CheckIsFriend(ctx context.Context, req *pb.CheckIsFriendReq) (*pb.CheckIsFriendResp, error) {
	return s.friendAPI.CheckIsFriend(ctx, req)
}

//GetUserInfo 获取用户信息
func (s *Service) GetUserInfo(ctx context.Context, req *pb.GetUserInfoReq) (*pb.GetUserInfoResp, error) {
	return s.commonAPI.GetUserInfo(ctx, req)
}




