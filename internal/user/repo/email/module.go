package email

import "time"

type VerifyCode struct {
	Identifier string    `json:"identifier"` // 唯一标识符
	Code       string    `json:"code"`       // 验证码内容
	Expiration time.Time `json:"expiration"` // 验证码过期时间
	Status     int       `json:"status"`     // 验证码状态，0表示未使用，1表示已使用
	CreatedAt  time.Time `json:"created_at"` // 创建时间
}
