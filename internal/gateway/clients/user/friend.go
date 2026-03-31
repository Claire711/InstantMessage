package user

import (
	pb "NeauIM/pb/User"
	log "NeauIM/pkg/log"
	"context"
)

// CheckIsFriend 检查是否是好友
func (c *Client) CheckIsFriend(ctx context.Context, userID uint64, friendEmail string) (string, bool, error) {
	// 获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[CheckIsFriend]客户端获取失败：", err)
		return "", false, err
	}
	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	// 调用RPC方法
	resp, err := client.CheckIsFriend(ctx, &pb.CheckIsFriendReq{
		UserId:      userID,
		FriendEmail: friendEmail,
	})
	if err != nil {
		log.Sugar.Error("[CheckIsFriend]调用RPC方法失败:", err)
		c.ResetOnConnError()
		return "", false, err
	}
	return resp.Message, resp.IsFriend, nil
}

//AddFriendApplication 添加好友申请
func (c *Client) AddFriendApplication(ctx context.Context, email string, friendEmail string) (string, error) {
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[AddFriendApplication]客户端获取失败：", err)
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := client.AddFriendApplication(ctx, &pb.AddFriendApplicationReq{
		Email: email,
		FriendEmail: friendEmail,
	})
	if err != nil {
		log.Sugar.Error("[AddFriendApplication]调用RPC方法失败:", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}

//HandleFriendApplication 处理好友申请
func (c *Client) HandleFriendApplication(ctx context.Context, from_email string, to_email string, result int32) (string, error) {
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[HandleFriendApplication]客户端获取失败：", err)
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	resp, err := client.HandleFriendApplication(ctx, &pb.HandleFriendApplicationReq{
		FromEmail: from_email,
		ToEmail:   to_email,
		Result:    result,
	})
	if err != nil {
		log.Sugar.Error("[HandleFriendApplication]调用RPC方法失败:", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}

//GetFriendList 获取好友列表
func (c *Client) GetFriendList(ctx context.Context, email string) (*pb.GetFriendListResp, error) {
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[GetFriendList]客户端获取失败：", err)
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := client.GetFriendList(ctx, &pb.GetUserInfoReq{
		Email: email,
	})
	if err != nil {
		log.Sugar.Error("[GetFriendList]调用RPC方法失败:", err)
		c.ResetOnConnError()
		return nil, err
	}
	return resp, nil
}