package chat

import (
	jwt "NeauIM/pkg/Jwt"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetChatHistory 获取聊天记录
// @route GET /chat/history
func (h *Handler) GetChatHistory(c *gin.Context) {
	// 从JWT token获取当前用户ID
	token := c.GetHeader("Authorization")
	if token == "" {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "token为空",
		})
		return
	}

	// token解析出当前用户id
	claims, _, err := jwt.NewJWTMiddleware().ParseToken(token)
	if err != nil {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "token解析失败: " + err.Error(),
		})
		return
	}
	userID := claims.UserID

	// 获取查询参数
	targetID := c.Query("target_id")
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")

	// 参数验证
	if targetID == "" {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "target_id不能为空",
		})
		return
	}

	// 解析参数
	targetIDUint, err := strconv.ParseUint(targetID, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "target_id格式错误",
		})
		return
	}

	pageInt, err := strconv.ParseInt(page, 10, 32)
	if err != nil || pageInt <= 0 {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "page参数格式错误",
		})
		return
	}

	pageSizeInt, err := strconv.ParseInt(pageSize, 10, 32)
	if err != nil || pageSizeInt <= 0 || pageSizeInt > 100 {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "page_size参数格式错误,范围1-100",
		})
		return
	}

	var startTimeUint, endTimeUint uint64
	if startTime != "" {
		startTimeUint, err = strconv.ParseUint(startTime, 10, 64)
		if err != nil {
			c.JSON(400, gin.H{
				"code":    400,
				"message": "start_time参数格式错误",
			})
			return
		}
	}

	if endTime != "" {
		endTimeUint, err = strconv.ParseUint(endTime, 10, 64)
		if err != nil {
			c.JSON(400, gin.H{
				"code":    400,
				"message": "end_time参数格式错误",
			})
			return
		}
	}

	// 调用client获取聊天记录
	resp, err := h.chatClient.GetChatHistory(c.Request.Context(), userID, targetIDUint, int32(pageInt), int32(pageSizeInt), startTimeUint, endTimeUint)
	if err != nil {
		c.JSON(500, gin.H{
			"code":    500,
			"message": "获取聊天记录失败: " + err.Error(),
		})
		return
	}

	// 返回成功响应
	c.JSON(200, gin.H{
		"code":    200,
		"message": "获取聊天记录成功",
		"data": gin.H{
			"messages":     resp.Messages,
			"total_count":  resp.TotalCount,
			"current_page": resp.CurrentPage,
			"page_size":    resp.PageSize,
			"has_more":     resp.HasMore,
		},
	})
}
