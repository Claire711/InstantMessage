package utils

import (
	"github.com/google/uuid"
	"math/rand"
	"strings"
	"time"
)

// GenerateUUIDBasedString 生成基于UUID的特定位数位随机字符串
func GenerateUUIDBasedString(bit int) string {
	// 生成UUID并去掉连字符
	uuidStr := uuid.New().String()
	uuidStr = strings.ReplaceAll(uuidStr, "-", "")

	// 取前bit位
	return uuidStr[:bit]
}

// GenerateRandomDigits 生成指定长度的随机数字字符串
func GenerateRandomDigits(length int) string {
	if length <= 0 {
		return ""
	}

	// 初始化随机数种子
	rand.Seed(time.Now().UnixNano())

	var sb strings.Builder
	// 确保第一位不为 0
	sb.WriteByte('1' + byte(rand.Intn(9))) // 1-9

	// 生成剩余的数字
	for i := 1; i < length; i++ {
		sb.WriteByte('0' + byte(rand.Intn(10))) // 0-9
	}

	return sb.String()
}
