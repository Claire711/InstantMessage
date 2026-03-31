package user

import (
	pb "NeauIM/pb/User"
	jwt "NeauIM/pkg/Jwt"
	log "NeauIM/pkg/log"
	"strconv"

	"github.com/gin-gonic/gin"
)

// SendAddFriendApplication 发送好友申请
// @route POST /users/send_add_friend_application
func (h *Handler) SendAddFriendApplication(c *gin.Context) {
	token := c.GetHeader("Authorization")
	userclaims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	userID := userclaims.UserID
	_ = userID
	friendEmail := c.Query("friend_email")
	if friendEmail == "" {
		c.JSON(400, gin.H{
			"error": "friend_email 不能为空！",
		})
		return
	}
	// 检查对方是否存在
	message, friendinfo, err := h.userClient.CheckUserExists(c, &pb.UserInfo{
		Email: friendEmail,
	})
	if err != nil {
		c.JSON(400, gin.H{
			"message": message,
			"error":   err.Error(),
		})
		return
	}
	if friendinfo == nil {
		c.JSON(400, gin.H{
			"message": message,
			"error":   "对方不存在！",
		})
		return
	}
	// 检查对方是否已经是好友
	message, isFriend, err := h.userClient.CheckIsFriend(c, userID, friendEmail)
	if err != nil {
		c.JSON(400, gin.H{
			"message": message,
			"error":   err.Error(),
		})
		return
	}
	if isFriend {
		c.JSON(400, gin.H{
			"message": message,
			"error":   "对方已经是好友！",
		})
		return
	}
	log.Sugar.Info("发送好友申请", userID, friendinfo.UserId)
	message, err = h.userClient.AddFriendApplication(c, userclaims.Email, friendEmail)
	if err != nil {
		c.JSON(400, gin.H{
			"message": message,
			"error":   err.Error(),
		})
		return
	}
	if err := h.notification.SendFriendNotification(userID, friendinfo.UserId, 1); err != nil {
		c.JSON(400, gin.H{
			"message": "发送好友申请失败！",
			"error":   err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "发送好友申请成功！",
	})
}

// HandleFriendApplication 处理好友申请
// @route POST /users/handle_friend_application
func (h *Handler) HandleFriendApplication(c *gin.Context) {
	token := c.GetHeader("Authorization")
	userClaims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	from_email := c.Query("from_email")
	if from_email == "" {
		c.JSON(400, gin.H{
			"error": "from_email 不能为空！",
		})
		return
	}
	to_email := userClaims.Email
	resultStr := c.Query("result")
	if resultStr == "" {
		c.JSON(400, gin.H{
			"error": "result 不能为空！",
		})
		return
	}
	result, err := strconv.ParseInt(resultStr, 10, 32)
	if err != nil {
		log.Sugar.Error("result转换int32失败", err)
		c.JSON(400, gin.H{
			"error": "处理好友申请失败！",
		})
		return
	}
	message, err := h.userClient.HandleFriendApplication(c, from_email, to_email, int32(result))
	if err != nil {
		c.JSON(400, gin.H{
			"message": message,
			"error":   err.Error(),
		})
		return
	}
	friendInfo, err := h.userClient.GetUserInfo(c, from_email, "")
	if err != nil {
		c.JSON(400, gin.H{
			"message": "获取好友信息失败！",
			"error":   err.Error(),
		})
		return
	}
	if result == 1 {
		err := h.notification.SendFriendNotification(userClaims.UserID, friendInfo.UserId, 2)
		if err != nil {
			c.JSON(400, gin.H{
				"message": "同意好友申请消息发送失败，但已经同意！",
				"error":   err.Error(),
			})
			return
		}
		c.JSON(200, gin.H{
			"message": "同意好友申请成功！",
		})
		return
	}
	if result == 0 {
		err := h.notification.SendFriendNotification(userClaims.UserID, friendInfo.UserId, 3)
		if err != nil {
			c.JSON(400, gin.H{
				"message": "拒绝好友申请消息发送失败，但已经拒绝！",
				"error":   err.Error(),
			})
		}
		c.JSON(200, gin.H{
			"message": "拒绝好友申请成功！",
		})
		return
	}
}

// GetFriendList 获取好友列表
// @route POST /users/get_friend_list
func (h *Handler) GetFriendList(c *gin.Context) {
	token := c.GetHeader("Authorization")
	userClaims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	message, err := h.userClient.GetFriendList(c, userClaims.Email)
	if err != nil {
		c.JSON(400, gin.H{
			"message": message.Message,
			"error":   err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "获取好友列表成功！",
		"data":    message.UserList,
	})
}
