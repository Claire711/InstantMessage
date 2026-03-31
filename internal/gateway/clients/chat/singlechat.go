package chat

import (
	pb "NeauIM/pb/Chat"
	log "NeauIM/pkg/log"
	"context"
	"time"
)

// SingleChat 发送消息
func (c *Client) SendMessage(ctx context.Context, info *pb.MessageInfo) (string, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[SendSingleChat]客户端获取失败:", err)
		return "", err
	}

	//创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	//调用rpc方法
	resp, err := client.SendSingleMessage(ctx, &pb.SingleChatReq{
		Message: info,
	})
	if err != nil {
		log.Sugar.Error("[SendSingleChat]调用RPC方法失败:", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}

// SaveOfflineMessage 保存离线消息
func (c *Client) SaveOfflineMessage(ctx context.Context, info *pb.MessageInfo) (string, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[SaveOfflineMessage]客户端获取失败:", err)
		return "", err
	}

	//创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	//调用rpc方法
	resp, err := client.SaveOfflineMessage(ctx, &pb.SaveOfflineMessageReq{
		Message: info,
	})
	if err != nil {
		log.Sugar.Error("[SaveOfflineMessage]调用RPC方法失败:", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}

// GetOfflineMessages 获取离线消息
func (c *Client) GetOfflineMessages(ctx context.Context, userID uint64) ([]*pb.MessageInfo, string, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[GetOfflineMessages]客户端获取失败:", err)
		return nil, "", err
	}

	//创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	//调用rpc方法
	resp, err := client.GetOfflineMessages(ctx, &pb.GetOfflineMessagesReq{
		UserId: userID,
	})
	if err != nil {
		log.Sugar.Error("[GetOfflineMessages]调用RPC方法失败:", err)
		c.ResetOnConnError()
		return nil, "", err
	}
	return resp.Messages, resp.Message, nil
}
