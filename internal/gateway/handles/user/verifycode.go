package user

import (
	"github.com/gin-gonic/gin"
	"regexp"
)

// GetVerifyCode 获取验证码
// @route GET /users/getVerifyCode
func (h *Handler) GetVerifyCode(c *gin.Context) {
	// 解析请求参数
	email := c.Query("email")
	// 参数验证
	if email == "" {
		c.JSON(400, gin.H{"error": "请填写邮箱！"})
		return
	}

	// 邮箱格式验证
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		c.JSON(400, gin.H{"error": "邮箱格式错误!"})
		return
	}

	// 调用Client层方法
	message, err := h.userClient.GetVerifyCode(c.Request.Context(), email)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})

		return
	}

	// 返回响应
	c.JSON(200, gin.H{
		"message": message,
		"status":  "success",
	})
}
