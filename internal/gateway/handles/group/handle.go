package group

import (
	handlecommon "NeauIM/internal/gateway/handles/common"
	clientcommon "NeauIM/internal/gateway/clients/common"
	"NeauIM/internal/gateway/clients/group"
	
)

type Handler struct {
	groupClient *group.Client
	notification *handlecommon.Notification
}

// NewGroupHandler 创建Group模块处理函数实例
func NewGroupHandler(GroupClient *clientcommon.Clients) *Handler {
	return &Handler{
		groupClient:   GroupClient.Group,
		notification: handlecommon.NewNotification(),
	}
}
