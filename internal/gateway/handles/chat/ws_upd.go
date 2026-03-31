package chat

import (
	jwt "NeauIM/pkg/Jwt"
	log "NeauIM/pkg/log"

	"github.com/gin-gonic/gin"
)

// WsUpdate http升级ws协议
// @route GET /ws/update
func (h *Handler) WsUpdate(c *gin.Context) {
	//解析参数: 优先从 Header 读取，浏览器 WebSocket 无法设置自定义 Header 时从 query 读取
	token := c.GetHeader("Authorization")
	if token == "" {
		token = c.Query("token")
	}
	if token == "" {
		c.JSON(400, gin.H{
			"message": "token为空",
		})
		return
	}
	//token解析出本人id
	claims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	userId := claims.UserID

	// 升级 HTTP 连接为 WebSocket 连接
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Sugar.Error("WebSocket升级失败:", err)
		c.JSON(500, gin.H{
			"error": "WebSocket升级失败",
		})
		return
	}
	// 注册WebSocket连接

	manager := GetWebSocketManager()
	manager.register(userId, conn)
}
