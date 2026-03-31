package message

import (
	"context"
)

type API interface {
	// SaveMessage 保存消息
	SaveMessage(ctx context.Context, msg *Message) (bool, error)
	// GetChatHistory 获取聊天记录
	GetChatHistory(ctx context.Context, userID, targetID uint64, page, pageSize int32, startTime, endTime uint64) ([]*Message, int32, error)
	// GetGroupChatHistory 获取群聊记录
	GetGroupChatHistory(ctx context.Context, groupID uint64, page, pageSize int32, startTime, endTime uint64) ([]*Message, int32, error)
	// SaveGroupMessage 保存群聊消息
	SaveGroupMessage(ctx context.Context, msg *Message) (bool, error)
	// GetOfflineMessages 获取并更新离线消息状态
	GetOfflineMessages(ctx context.Context, userID uint64) ([]*Message, error)
}

func NewAPI() API {
	return newMessageRepo()
}
