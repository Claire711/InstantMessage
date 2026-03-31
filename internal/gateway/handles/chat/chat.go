package chat

import (
	jwt "NeauIM/pkg/Jwt"
	"strconv"

	"github.com/gin-gonic/gin"
)

// SendMessage 发送消息
// @route POST /chat/sendmessage
func (h *Handler) SendMessage(c *gin.Context) {
	token := c.GetHeader("Authorization")
	toIdStr := c.Query("to_id")
	message := c.Query("message")
	if toIdStr == "" {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "to_id不能为空",
		})
		return
	}
	if message == "" {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "message不能为空",
		})
		return
	}
	claims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "token解析失败: " + err.Error(),
		})
		return
	}
	userID := claims.UserID
	toId, err := strconv.ParseUint(toIdStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "to_id格式错误: " + err.Error(),
		})
		return 
	}
	manager := GetWebSocketManager()
	manager.SendMessageToUser(&Message{
		FromId: userID,
		ToId:   toId,
		Content: message,
		Type:    0,
	}, 0)
	if err != nil {
		c.JSON(500, gin.H{
			"code":    500,
			"message": "发送消息失败: " + err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"code":    200,
		"message": message,
		})
}
