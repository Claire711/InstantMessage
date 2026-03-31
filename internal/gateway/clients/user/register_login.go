package user

import (
	pb "NeauIM/pb/User"
	log "NeauIM/pkg/log"
	"context"
)

// Register 调用User服务的注册方法
func (c *Client) Register(ctx context.Context, user *pb.UserInfo, code string) (string, string, string, error) {
	// 获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[Register]客户端获取失败：", err)
		return "", "", "", err
	}
	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	// 调用RPC方法
	resp, err := client.Register(ctx, &pb.RegisterReq{
		UserInfo: user,
		Code:     code,
	})
	if err != nil {
		log.Sugar.Warn("[Register]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", "", "", err
	}
	//返回状态消息 token refreshtoken
	return resp.Message, resp.Token, resp.RefreshToken, nil
}

// Login 登录
func (c *Client) Login(ctx context.Context, email, password string) (string, string, string, error) {
	// 获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[Login]客户端获取失败：", err)
		return "", "", "", err
	}
	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	// 调用RPC方法
	resp, err := client.Login(ctx, &pb.LoginReq{
		Email:    email,
		Password: password,
	})
	if err != nil {
		log.Sugar.Error("[Login]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", "", "", err
	}
	//返回状态消息 token refreshtoken
	return resp.Message, resp.Token, resp.RefreshToken, nil
}
