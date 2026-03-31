package manager

import (
	"NeauIM/internal/gateway/clients/common"
	"NeauIM/internal/gateway/handles/chat"
	"NeauIM/internal/gateway/handles/group"
	"NeauIM/internal/gateway/handles/user"
)

type Handlers struct {
	User  *user.Handler
	Chat  *chat.Handler
	Group *group.Handler
}

func NewHandlers(clients *common.Clients) *Handlers {
	return &Handlers{
		User:  user.NewUserHandler(clients),
		Chat:  chat.NewChatHandler(clients),
		Group: group.NewGroupHandler(clients),
	}
}
