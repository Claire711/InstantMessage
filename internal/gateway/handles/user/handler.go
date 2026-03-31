package user

import (
	handlecommon "NeauIM/internal/gateway/handles/common"
	clientcommon "NeauIM/internal/gateway/clients/common"
	"NeauIM/internal/gateway/clients/user"
	
)

// UserHandler User模块处理函数
type Handler struct {
	userClient *user.Client
	notification *handlecommon.Notification
}

// NewUserHandler 创建User模块处理函数实例
func NewUserHandler(userClient *clientcommon.Clients) *Handler {
	return &Handler{
		userClient:   userClient.User,
		notification: handlecommon.NewNotification(),
	}
}
