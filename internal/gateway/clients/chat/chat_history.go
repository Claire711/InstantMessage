package chat

import (
	pb "NeauIM/pb/Chat"
	log "NeauIM/pkg/log"
	"context"
	"time"
)

// GetChatHistory 获取聊天记录
func (c *Client) GetChatHistory(ctx context.Context, userID, targetID uint64, page, pageSize int32, startTime, endTime uint64) (*pb.GetChatHistoryResp, error) {
	// 获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[GetChatHistory]客户端获取失败:", err)
		return nil, err
	}

	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()

	// 设置默认值
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100 // 限制最大每页100条
	}

	// 调用RPC方法
	resp, err := client.GetChatHistory(ctx, &pb.GetChatHistoryReq{
		UserId:    userID,
		TargetId:  targetID,
		Page:      page,
		PageSize:  pageSize,
		StartTime: startTime,
		EndTime:   endTime,
	})
	if err != nil {
		log.Sugar.Error("[GetChatHistory]调用RPC方法失败:", err)
		c.ResetOnConnError()
		return nil, err
	}

	return resp, nil
}
