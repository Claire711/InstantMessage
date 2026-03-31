package user

import (
	pb "NeauIM/pb/User"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Register 注册
// @route POST /users/register
func (h *Handler) Register(c *gin.Context) {
	userName := c.Query("user_name")
	passWord := c.Query("password")
	email := c.Query("email")
	sex0 := c.Query("sex")
	sex, _ := strconv.ParseInt(sex0, 10, 32)
	code := c.Query("code")

	message, token, refreshtoken, err := h.userClient.Register(c.Request.Context(), &pb.UserInfo{Email: email, Password: passWord, UserName: userName, Sex: int32(sex)}, code)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{
		"message":      message,
		"token":        token,
		"refreshtoken": refreshtoken,
		"status":       "success",
	})
}

// Login 登录
// @route POST /users/login
func (h *Handler) Login(c *gin.Context) {
	userName := c.Query("email")
	passWord := c.Query("password")
	message, token, refreshtoken, err := h.userClient.Login(c.Request.Context(), userName, passWord)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{
		"message":      message,
		"token":        token,
		"refreshtoken": refreshtoken,
		"status":       "success",
	})

}
