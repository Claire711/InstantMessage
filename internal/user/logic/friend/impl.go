package friend

import (
	"NeauIM/internal/user/logic/common"
	"NeauIM/internal/user/repo/userinfo"
	pb "NeauIM/pb/User"
	pbCommon "NeauIM/pb/common"
	log "NeauIM/pkg/log"
	"context"
	"strconv"

	"go.uber.org/zap"
)

type impl struct {
	userCommonAPI common.API
	userInfoRepo  userinfo.API
}

func (i *impl) GetFriendList(ctx context.Context, req *pb.GetUserInfoReq) (*pb.GetFriendListResp, error) {
	result := &pb.GetFriendListResp{
		Message:  "获取好友列表失败",
		Status:   pbCommon.StatusCode_STATUS_FRIEND_ERROR,
		UserList: nil,
	}
	userInfo, err := i.userInfoRepo.GetUserInfoByEmail(ctx, req.GetEmail())
	if err != nil {
		log.Logger.Error("GetFriendList: 获取用户信息失败", zap.Error(err))
		return result, err
	}
	if userInfo == nil {
		log.Logger.Warn("GetFriendList: 用户信息不存在", zap.String("email", req.Email))
		return result, nil
	}
	var friendList []*pb.UserInfo
	for _, friendID := range userInfo.FriendIDs {
		friendInfo, err := i.userInfoRepo.GetUserInfoByID(ctx, friendID)
		if err != nil {
			log.Logger.Error("GetFriendList: 获取好友信息失败", zap.String("friendID", strconv.FormatUint(friendID, 10)), zap.Error(err))
			continue
		}
		if friendInfo == nil {
			log.Logger.Warn("GetFriendList: 好友信息不存在", zap.String("friendID", strconv.FormatUint(friendID, 10)))
			continue
		}
		friendList = append(friendList, &pb.UserInfo{
			UserName: friendInfo.UserName,
			Email:    friendInfo.Email,
			Sex:      friendInfo.Sex,
		})
	}
	return &pb.GetFriendListResp{
		Status:   pbCommon.StatusCode_STATUS_OK,
		Message:  "获取好友列表成功",
		UserList: friendList,
	}, nil
}


// AddFriendApplication 添加好友申请
func (i *impl) AddFriendApplication(ctx context.Context, req *pb.AddFriendApplicationReq) (*pb.AddFriendApplicationResp, error) {
	result := &pb.AddFriendApplicationResp{
		Message: "添加好友申请失败",
		Status:  pbCommon.StatusCode_STATUS_FRIEND_ERROR,
	}
	err := i.userInfoRepo.AddFriendApplication(ctx, req.Email, req.FriendEmail)
	if err != nil {
		log.Sugar.Error("AddFriendApplication: 添加好友申请失败:", err)
		result.Message = "添加好友申请失败"
		return result, err
	}
	return &pb.AddFriendApplicationResp{	
		Message: "添加好友申请成功",
		Status:  pbCommon.StatusCode_STATUS_OK,
	}, nil
}

//HandleFriendApplication 处理好友申请
func (i *impl) HandleFriendApplication(ctx context.Context, req *pb.HandleFriendApplicationReq) (*pb.HandleFriendApplicationResp, error) {
	result := &pb.HandleFriendApplicationResp{
		Message: "处理好友申请失败",
		Status:  pbCommon.StatusCode_STATUS_FRIEND_ERROR,
	}
	userInfo, err := i.userInfoRepo.GetUserInfoByEmail(ctx, req.ToEmail)
	if err != nil {
		log.Sugar.Error("HandleFriendApplication: 获取用户信息失败:", err)
		result.Message = "获取用户信息失败"
		return result, err
	}
	if userInfo == nil {
		log.Sugar.Warn("HandleFriendApplication: 用户信息不存在", zap.String("email", req.ToEmail))
		return result, nil
	}
	friendInfo, err := i.userInfoRepo.GetUserInfoByEmail(ctx, req.FromEmail)
	if err != nil {
		log.Sugar.Error("HandleFriendApplication: 获取好友信息失败:", err)
		result.Message = "获取好友信息失败"
		return result, err
	}
	if friendInfo == nil {
		log.Sugar.Warn("HandleFriendApplication: 好友信息不存在", zap.String("email", req.FromEmail))
		return result, nil
	}

	//检查redis中是否存在好友申请
	ok, err := i.userInfoRepo.GetFriendApplication(ctx, req.FromEmail, req.ToEmail)
	if err != nil {
		log.Sugar.Error("HandleFriendApplication: 获取好友申请失败:", err)
		result.Message = "获取好友申请失败"
		return result, err
	}
	if !ok {
		result.Message = "好友申请不存在"
		return result, nil
	}

	if req.Result == 1 {
		err = i.userInfoRepo.AddFriend(ctx, userInfo.UserID, friendInfo.UserID)
		if err != nil {
			log.Sugar.Error("HandleFriendApplication: 添加好友失败:", err)
			result.Message = "添加好友失败"
			return result, err
		}
		result.Message = "同意好友申请成功"
		} else if req.Result == 0 {
		result.Message = "拒绝好友申请成功"
	}
	//删除redis中的好友申请
	err = i.userInfoRepo.DeleteFriendApplication(ctx, req.FromEmail, req.ToEmail)
	if err != nil {
		log.Sugar.Error("HandleFriendApplication: 删除好友申请失败:", err)
		result.Message = "删除好友申请失败"
		return result, err
	}
	return &pb.HandleFriendApplicationResp{
		Message: result.Message,
		Status:  pbCommon.StatusCode_STATUS_OK,
	}, nil
}

// CheckIsFriend 检查是否是好友
func (i *impl) CheckIsFriend(ctx context.Context, req *pb.CheckIsFriendReq) (*pb.CheckIsFriendResp, error) {
	result := &pb.CheckIsFriendResp{
		Message:  "检查是否是好友失败",
		Status:   pbCommon.StatusCode_STATUS_FRIEND_ERROR,
		IsFriend: false,
	}
	// 获取自己信息
	userInfo, err := i.userInfoRepo.GetUserInfoByID(ctx, req.UserId)
	if err != nil {
		log.Sugar.Error("CheckIsFriend: 获取用户信息失败:", err)
		result.Message = "获取用户信息失败"
		return result, err
	}
	// 获取好友信息
	friendInfo, err := i.userInfoRepo.GetUserInfoByEmail(ctx, req.FriendEmail)
	if err != nil {
		log.Sugar.Error("CheckIsFriend: 获取好友信息失败:", err)
		result.Message = "获取好友信息失败"
		return result, err
	}
	// 判断是否已是好友
	for _, fid := range userInfo.FriendIDs {
		if fid == friendInfo.UserID {
			log.Sugar.Warn("CheckIsFriend: 好友已存在")
			result.Message = "好友已存在"
			result.IsFriend = true
			return result, nil
		}
	}
	result.Message = "不是好友"
	return result, nil
}
