package common

import (
	handles "NeauIM/internal/gateway/handles/manager"
	mw "NeauIM/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(handler *handles.Handlers, engine *gin.Engine) {
	engine.Use(mw.Cors(), mw.JWT())

	// ===== User 路由 =====
	users := engine.Group("/users")
	{
		// 公开路由 (通过 JWT skipPaths 跳过认证)
		users.GET("/getVerifyCode", handler.User.GetVerifyCode)
		users.POST("/register", handler.User.Register)
		users.POST("/login", handler.User.Login)

		// 需要认证
		users.POST("/uploadavatar", handler.User.UploadAvatar)
		users.POST("/getavatar", handler.User.GetAvatar)
		users.POST("/send_add_friend_application", handler.User.SendAddFriendApplication)
		users.POST("/handle_friend_application", handler.User.HandleFriendApplication)
		users.POST("/get_friend_list", handler.User.GetFriendList)
	}

	// ===== Group 路由 =====
	group := engine.Group("/group")
	{
		group.POST("/create", handler.Group.CreateGroup)
		group.GET("/info", handler.Group.GetGroupInfo)
		group.POST("/join", handler.Group.JoinGroupApplication)
		group.POST("/handle_join", handler.Group.HandleJoinGroupApplication)
		group.POST("/invite", handler.Group.InviteUserToGroup)
		group.POST("/handle_invite", handler.Group.HandleInviteUserToGroup)
		group.POST("/remove", handler.Group.RemoveUserFromGroup)
	}

	// ===== Chat 路由 =====
	chat := engine.Group("/chat")
	{
		chat.POST("/sendmessage", handler.Chat.SendMessage)
		chat.GET("/history", handler.Chat.GetChatHistory)
	}

	// ===== WebSocket =====
	engine.GET("/ws/update", handler.Chat.WsUpdate)
}
