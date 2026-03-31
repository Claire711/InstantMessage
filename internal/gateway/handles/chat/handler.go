package chat

import (
	"NeauIM/internal/gateway/clients/chat"
	"NeauIM/internal/gateway/clients/common"
)

// Handler Chat模块处理函数
type Handler struct {
	chatClient *chat.Client
}

// NewChatHandler 创建Chat模块处理函数实例
func NewChatHandler(chatClient *common.Clients) *Handler {
	newWebSocketManager(chatClient.Chat)
	return &Handler{chatClient: chatClient.Chat}
}
