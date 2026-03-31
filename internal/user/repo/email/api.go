package email

import (
	"NeauIM/conf"
	"context"
	"time"
)

type API interface {
	// SaveCode 保存验证码
	SaveCode(ctx context.Context, identifier string, code string, expiration time.Duration) error
	// GetEmailConfig 获取邮箱配置
	GetEmailConfig(ctx context.Context) *conf.EmailConfig
	// GetLockTime 获取锁的时间
	GetLockTime(ctx context.Context, identifier string) (int64, error)
	// VerifyCode 验证验证码
	VerifyCode(ctx context.Context, identifier string, code string) (bool, error)
}

func New() API {
	return NewEmailRepo()
}
