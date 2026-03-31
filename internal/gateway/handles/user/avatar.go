package user

import (
	"github.com/gin-gonic/gin"
)

// UploadAvatar 上传头像
// @route POST /users/uploadavatar
func (h *Handler) UploadAvatar(c *gin.Context) {
	token := c.GetHeader("Authorization")
	fileExt := c.Query("file_ext")
	file, err := c.FormFile("image")
	if token == "" {
		c.JSON(400, gin.H{
			"error": "token不能为空！",
		})
		return
	}
	if fileExt == "" {
		c.JSON(400, gin.H{
			"error": "文件格式不能为空",
		})
	}
	if err != nil {
		c.JSON(400, gin.H{
			"error": "头像上传失败:" + err.Error(),
		})
	}
	//讲图片转化为字节切片
	sr, err := file.Open()
	if err != nil {
		c.JSON(500, gin.H{
			"error": "文件打开失败：" + err.Error()})
		return
	}
	buffer := make([]byte, file.Size)
	_, err = sr.Read(buffer)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "文件读取失败：" + err.Error(),
		})
		return
	}

	message, err := h.userClient.UploadAvatar(c.Request.Context(), token, buffer, fileExt)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{
		"message": message,
		"status":  "success",
	})
}

// GetAvatar 获取头像
// @route POST /users/getavatar
func (h *Handler) GetAvatar(c *gin.Context) {
	userId := c.Query("user_id")
	if userId == "" {
		c.JSON(400, gin.H{
			"error": "查询的userid不能为空",
		})
		return
	}
	message, avatarurl, err := h.userClient.GetAvatar(c.Request.Context(), userId)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "获取头像失败：" + err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message":   message,
		"avatarurl": avatarurl,
		"status":    "success",
	})
}
