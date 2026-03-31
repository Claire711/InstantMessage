package common

import (
	"NeauIM/internal/gateway/clients/chat"
	"NeauIM/internal/gateway/clients/group"
	"NeauIM/internal/gateway/clients/user"
	"NeauIM/pkg/registry"
)

// Clients 管理所有RPC客户端
type Clients struct {
	User  *user.Client
	Chat  *chat.Client
	Group *group.Client
}

// NewClients 创建所有客户端，通过注册中心发现服务
func NewClients(regClient *registry.RegistryClient) *Clients {
	return &Clients{
		User:  user.NewClient(regClient),
		Chat:  chat.NewClient(regClient),
		Group: group.NewClient(regClient),
	}
}
