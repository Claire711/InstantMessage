package common

import (
	pb "NeauIM/pb/User"
	"NeauIM/pb/common"
	log "NeauIM/pkg/log"
	"context"
	"go.uber.org/zap"
)

func (i *impl) GetUserInfo(ctx context.Context, req *pb.GetUserInfoReq) (*pb.GetUserInfoResp, error) {
	if req.UserName != "" {
		return i.getUserInfoByName(ctx, req.UserName)
	} else if req.Email != "" {
		return i.getUserInfoByEmail(ctx, req.Email)
	}

	result := &pb.GetUserInfoResp{
		Status:   common.StatusCode_STATUS_ERROR,
		UserInfo: nil,
		Message:  "用户名或邮箱不能为空",
	}
	log.Logger.Warn("获取用户信息失败", zap.String("reason", "用户名或邮箱不能为空"))
	return result, nil
}

func (i *impl) getUserInfoByName(ctx context.Context, userName string) (*pb.GetUserInfoResp, error) {
	userInfo, err := i.userInfoRepo.GetUserInfoByName(ctx, userName)
	result := &pb.GetUserInfoResp{
		Status:   common.StatusCode_STATUS_ERROR,
		UserInfo: nil,
	}
	if err != nil {
		log.Logger.Error("通过用户名获取用户信息失败", zap.String("userName", userName), zap.Error(err))
		result.Message = "获取用户信息失败"
		return result, err
	}
	if userInfo == nil {
		log.Logger.Warn("用户信息不存在", zap.String("userName", userName))
		return result, err
	}

	return &pb.GetUserInfoResp{
		Status:  common.StatusCode_STATUS_OK,
		Message: "获取用户信息成功",
		UserInfo: &pb.UserInfo{
			UserId:   userInfo.UserID,
			UserName: userInfo.UserName,
			Email:    userInfo.Email,
			Sex:      userInfo.Sex,
		},
	}, nil
}

func (i *impl) getUserInfoByEmail(ctx context.Context, email string) (*pb.GetUserInfoResp, error) {
	userInfo, err := i.userInfoRepo.GetUserInfoByEmail(ctx, email)
	result := &pb.GetUserInfoResp{
		Status:   common.StatusCode_STATUS_ERROR,
		UserInfo: nil,
	}
	if err != nil {
		log.Logger.Error("通过邮箱获取用户信息失败", zap.String("email", email), zap.Error(err))
		result.Message = "获取用户信息失败"
		return result, err
	}
	if userInfo == nil {
		log.Logger.Warn("用户信息不存在", zap.String("email", email))
		result.Message = "用户信息不存在"
		return result, err
	}
	return &pb.GetUserInfoResp{
		Status:  common.StatusCode_STATUS_OK,
		Message: "获取用户信息成功",
		UserInfo: &pb.UserInfo{
			UserId:   userInfo.UserID,
			UserName: userInfo.UserName,
			Email:    userInfo.Email,
			Sex:      userInfo.Sex,
		},
	}, nil
}
