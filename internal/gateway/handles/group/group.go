package group

import (
	jwt "NeauIM/pkg/Jwt"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateGroup 创建群
// @route POST /group/create
func (h *Handler) CreateGroup(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		c.JSON(400, gin.H{
			"error": "token不能为空",
		})
		return
	}
	groupName := c.Query("group_name")
	if groupName == "" {
		c.JSON(400, gin.H{
			"error": "群名称不能为空",
		})
		return
	}

	userClaims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	message, err := h.groupClient.CreateGroup(c.Request.Context(), userClaims.UserID, groupName)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{
		"message": message,
		"status":  "success",
	})
}

// GetGroupInfo 获取群信息
// @route GET /group/info
func (h *Handler) GetGroupInfo(c *gin.Context) {
	groupIdStr := c.Query("group_id")
	if groupIdStr == "" {
		c.JSON(400, gin.H{
			"error": "群ID不能为空",
		})
		return
	}
	groupID, err := strconv.ParseUint(groupIdStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "群ID格式错误",
		})
		return
	}
	message, err := h.groupClient.GetGroupInfo(c.Request.Context(), groupID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{
		"message": message,
		"status":  "success",
	})
}

// JoinGroupApplication 发送加入群申请
// @route POST /group/join
func (h *Handler) JoinGroupApplication(c *gin.Context) {
	token := c.GetHeader("Authorization")
	claims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	groupIdStr := c.Query("group_id")
	if groupIdStr == "" {
		c.JSON(400, gin.H{
			"error": "群ID不能为空",
		})
		return
	}
	groupID, err := strconv.ParseUint(groupIdStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "群ID格式错误",
		})
		return
	}
	userID, err := strconv.ParseUint(claims.Id, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "用户ID格式错误",
		})
		return
	}
	message, err := h.groupClient.JoinGroupApplication(c.Request.Context(), groupID, userID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	//发送申请到群管理员和群主
	groupInfo, err := h.groupClient.GetGroupInfo(c.Request.Context(), groupID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	for _, adminID := range groupInfo.AdminIds {
		h.notification.SendGroupNotification(userID, adminID, groupID, 1)
	}
	ownerID := groupInfo.GroupInfo.OwnerId
	h.notification.SendGroupNotification(userID, ownerID, groupID, 1)
	c.JSON(200, gin.H{
		"message": message,
		"status":  "success",
	})
}

// HandleJoinGroupApplication 处理加入群申请
// @route POST /group/handle_join
func (h *Handler) HandleJoinGroupApplication(c *gin.Context) {
	token := c.GetHeader("Authorization")
	claims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	groupIdStr := c.Query("group_id")
	if groupIdStr == "" {
		c.JSON(400, gin.H{
			"error": "群ID不能为空",
		})
		return
	}
	groupID, err := strconv.ParseUint(groupIdStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "群ID格式错误",
		})
		return
	}
	userID, err := strconv.ParseUint(claims.Id, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "用户ID格式错误",
		})
		return
	}
	resultStr := c.Query("result")
	if resultStr == "" {
		c.JSON(400, gin.H{
			"error": "处理结果不能为空",
		})
		return
	}
	result, err := strconv.ParseInt(resultStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "处理结果格式错误",
		})
		return
	}
	message, err := h.groupClient.HandleJoinGroupApplication(c.Request.Context(), groupID, userID, uint64(result))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	//发送处理结果到申请用户
	if result == 1 {
		h.notification.SendGroupNotification(userID, groupID, groupID, 2)
	} else {
		h.notification.SendGroupNotification(userID, groupID, groupID, 3)
	}
	c.JSON(200, gin.H{
		"message": message,
		"status":  "success",
	})
}

// InviteUserToGroup 邀请用户加入群
// @route POST /group/invite
func (h *Handler) InviteUserToGroup(c *gin.Context) {
	token := c.GetHeader("Authorization")
	claims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	groupIdStr := c.Query("group_id")
	if groupIdStr == "" {
		c.JSON(400, gin.H{
			"error": "群ID不能为空",
		})
		return
	}
	toIdStr := c.Query("to_id")
	if toIdStr == "" {
		c.JSON(400, gin.H{
			"error": "被邀请用户ID不能为空",
		})
		return
	}
	toID, err := strconv.ParseUint(toIdStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "被邀请用户ID格式错误",
		})
		return
	}
	groupID, err := strconv.ParseUint(groupIdStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "群ID格式错误",
		})
		return
	}
	userID, err := strconv.ParseUint(claims.Id, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "用户ID格式错误",
		})
		return
	}
	message, err := h.groupClient.InviteUserToGroup(c.Request.Context(), userID, toID, groupID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	//发送邀请到被邀请用户
	h.notification.SendGroupNotification(userID, toID, groupID, 4)
	c.JSON(200, gin.H{
		"message": message,
		"status":  "success",
	})
}

// HandleInviteUserToGroup 处理群邀请
// @route POST /group/handle_invite
func (h *Handler) HandleInviteUserToGroup(c *gin.Context) {
	token := c.GetHeader("Authorization")
	claims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	groupIdStr := c.Query("group_id")
	if groupIdStr == "" {
		c.JSON(400, gin.H{
			"error": "群ID不能为空",
		})
		return
	}
	groupID, err := strconv.ParseUint(groupIdStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "群ID格式错误",
		})
		return
	}
	userID, err := strconv.ParseUint(claims.Id, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "用户ID格式错误",
		})
		return
	}
	resultStr := c.Query("result")
	if resultStr == "" {
		c.JSON(400, gin.H{
			"error": "处理结果不能为空",
		})
		return
	}
	result, err := strconv.ParseInt(resultStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "处理结果格式错误",
		})
		return
	}
	message, err := h.groupClient.HandleInviteUserToGroup(c.Request.Context(), groupID, userID, uint64(result))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	groupInfo, err := h.groupClient.GetGroupInfo(c.Request.Context(), groupID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	for _, adminID := range groupInfo.AdminIds {
		if result == 1 {
			h.notification.SendGroupNotification(userID, adminID, groupID, 5)
		} else {
			h.notification.SendGroupNotification(userID, adminID, groupID, 6)
		}
	}
	ownerID := groupInfo.GroupInfo.OwnerId
	if result == 1 {
		h.notification.SendGroupNotification(userID, ownerID, groupID, 5)
	} else {
		h.notification.SendGroupNotification(userID, ownerID, groupID, 6)
	}
	c.JSON(200, gin.H{
		"message": message,
		"status":  "success",
	})
}

// RemoveUserFromGroup 移除群成员
// @route POST /group/remove
func (h *Handler) RemoveUserFromGroup(c *gin.Context) {
	token := c.GetHeader("Authorization")
	claims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	groupIdStr := c.Query("group_id")
	if groupIdStr == "" {
		c.JSON(400, gin.H{
			"error": "群ID不能为空",
		})
		return
	}
	toIdStr := c.Query("to_id")
	if toIdStr == "" {
		c.JSON(400, gin.H{
			"error": "被移除用户ID不能为空",
		})
		return
	}
	toID, err := strconv.ParseUint(toIdStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "被移除用户ID格式错误",
		})
		return
	}
	groupID, err := strconv.ParseUint(groupIdStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "群ID格式错误",
		})
		return
	}
	userID, err := strconv.ParseUint(claims.Id, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "用户ID格式错误",
		})
		return
	}
	message, err := h.groupClient.RemoveUserFromGroup(c.Request.Context(), userID, toID, groupID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	h.notification.SendGroupNotification(userID, toID, groupID, 7)
	c.JSON(200, gin.H{
		"message": message,
		"status":  "success",
	})
}
