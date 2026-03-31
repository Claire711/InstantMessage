package email

import (
	"NeauIM/conf"
	"NeauIM/pkg/email"
	"NeauIM/pkg/redis"
	"context"
	"strconv"
	"time"
)

type EmailRepo struct {
	client *redis.Client
	prefix string
	config *conf.EmailConfig
}

// NewEmailRepo 创建一个新的验证码存储库实例
func NewEmailRepo() *EmailRepo {
	return &EmailRepo{
		client: redis.Instance(),
		prefix: "verify_code:",
		config: email.GetEmailConfig(),
	}
}

func (e *EmailRepo) SaveCode(ctx context.Context, identifier string, code string, expiration time.Duration) error {
	key := e.prefix + identifier
	// 0. 设置一个超时时间，避免 Redis 操作阻塞
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// 1.使用 Redis 的 SET 命令设置验证码，设置过期时间
	status := e.client.Rdb.Set(ctx, key, code, expiration)
	if status.Err() != nil {
		return status.Err()
	}
	return nil
}

func (e *EmailRepo) GetEmailConfig(ctx context.Context) *conf.EmailConfig {
	return e.config
}

// GetLockTime 获取锁的时间
func (e *EmailRepo) GetLockTime(ctx context.Context, identifier string) (int64, error) {
	key := e.prefix + identifier + ":lock"
	now := time.Now().Unix()
	nowStr := strconv.FormatInt(now, 10)
	status := e.client.Rdb.SetNX(ctx, key, nowStr, 60*time.Second)
	if status.Err() != nil {
		return 0, status.Err()
	}
	val, err := e.client.Rdb.Get(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	timestamp, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, err
	}
	return timestamp, nil
}

func (e *EmailRepo) VerifyCode(ctx context.Context, identifier string, code string) (bool, error) {
	key := e.prefix + identifier
	storedCode, err := e.client.Rdb.Get(ctx, key).Result()
	if err != nil && err != e.client.Nil {
		return false, err
	}
	if storedCode == code {
		// 验证码匹配，删除验证码
		e.client.Rdb.Del(ctx, key)
		return true, nil
	}
	return false, nil
}
