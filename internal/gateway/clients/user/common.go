package user

import (
	pb "NeauIM/pb/User"
	log "NeauIM/pkg/log"
	"context"
)

// CheckUserExists 检查用户是否存在
func (c *Client) CheckUserExists(ctx context.Context, user *pb.UserInfo) (string, *pb.UserInfo, error) {
	// 获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[CheckUserExists]客户端获取失败：", err)
		return "", nil, err
	}
	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	// 调用RPC方法
	resp, err := client.GetUserInfo(ctx, &pb.GetUserInfoReq{
		Email:    user.Email,
		UserName: user.UserName,
	})
	if err != nil {
		log.Sugar.Warn("[CheckUserExists]调用RPC方法失败:", err)
		c.ResetOnConnError()
		return "", nil, err
	}
	return resp.Message, resp.UserInfo, nil
}

func(c *Client) GetUserInfo(ctx context.Context, email string, userName string) (*pb.UserInfo, error) {
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[GetUserInfo]客户端获取失败：", err)
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := client.GetUserInfo(ctx, &pb.GetUserInfoReq{
		Email:    email,
		UserName: userName,
	})
	if err != nil {
		log.Sugar.Error("[GetUserInfo]调用RPC方法失败:", err)
		c.ResetOnConnError()
		return nil, err
	}
	return resp.UserInfo, nil	
}