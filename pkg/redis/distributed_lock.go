package redis

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// DistributedLock Redis分布式锁
type DistributedLock struct {
	client redis.Cmdable
	key    string
	value  string
	ttl    time.Duration
	mu     sync.Mutex 
}

// LockManager 分布式锁管理器
type LockManager struct {
	client redis.Cmdable
	mu     sync.RWMutex
	locks  map[string]*DistributedLock
}

var (
	lockManagerInstance *LockManager
	lockManagerOnce     sync.Once
)

// GetLockManager 获取锁管理器单例
func getLockManager(client redis.Cmdable) *LockManager {
	lockManagerOnce.Do(func() {
		lockManagerInstance = &LockManager{
			client: client,
			locks:  make(map[string]*DistributedLock),
		}
	})
	return lockManagerInstance
}

// GetLock 获取或创建锁实例
func (lm *LockManager) getLock(key string, ttl time.Duration) *DistributedLock {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	// 检查是否已存在该key的锁实例
	if lock, exists := lm.locks[key]; exists {
		// 如果TTL不同，更新TTL
		if lock.ttl != ttl {
			lock.ttl = ttl
		}
		return lock
	}

	// 创建新的锁实例
	lock := &DistributedLock{
		client: lm.client,
		key:    key,
		value:  fmt.Sprintf("%d", time.Now().UnixNano()),
		ttl:    ttl,
	}

	lm.locks[key] = lock
	return lock
}


// TryLock 尝试获取锁（非阻塞）
func (dl *DistributedLock) tryLock(ctx context.Context) (bool, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	// 使用SET NX EX命令实现原子性加锁
	result := dl.client.SetNX(ctx, dl.key, dl.value, dl.ttl)
	return result.Result()
}

// Lock 获取锁（阻塞模式）
func (dl *DistributedLock) lock(ctx context.Context, timeout time.Duration) (bool, error) {
	deadline := time.Now().Add(timeout)
	// 增加重试间隔，减少Redis压力
	 retryInterval := 50 * time.Millisecond 

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		default:
			acquired, err := dl.tryLock(ctx)
			if err != nil {
				return false, err
			}
			if acquired {
				return true, nil
			}
			// 等待后重试
			time.Sleep(retryInterval)
		}
	}

	return false, fmt.Errorf("获取锁失败：超时(%v)", timeout)
}

// Unlock 释放锁
func (dl *DistributedLock) unlock(ctx context.Context,lockManager *LockManager) error {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	// 使用Lua脚本确保原子性释放锁
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`

	result := dl.client.Eval(ctx, script, []string{dl.key}, []interface{}{dl.value})
	_, err := result.Result()
	if err == nil {
		lockManager.mu.Lock()
		delete(lockManager.locks, dl.key)
		lockManager.mu.Unlock()
	}
	return err
}

// Refresh 刷新锁的过期时间
func (dl *DistributedLock) refresh(ctx context.Context) (bool, error) {
	dl.mu.Lock()
	defer dl.mu.Unlock()

	// 使用Lua脚本确保原子性刷新
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("expire", KEYS[1], ARGV[2])
		else
			return 0
		end
	`

	result := dl.client.Eval(ctx, script, []string{dl.key}, []interface{}{dl.value, int(dl.ttl.Seconds())})
	refreshed, err := result.Int()
	if err != nil {
		return false, err
	}

	return refreshed == 1, nil
}

// IsLocked 检查锁是否被持有
func (dl *DistributedLock) isLocked(ctx context.Context) (bool, error) {
	value, err := dl.client.Get(ctx, dl.key).Result()
	if err == redis.Nil {
		return false, nil // 锁不存在
	}
	if err != nil {
		return false, err
	}

	return value == dl.value, nil
}

// GetLockInfo 获取锁信息
func (dl *DistributedLock) getLockInfo(ctx context.Context) (map[string]interface{}, error) {
	value, err := dl.client.Get(ctx, dl.key).Result()
	if err == redis.Nil {
		return map[string]interface{}{
			"locked": false,
			"value":  nil,
			"ttl":    -1,
		}, nil
	}
	if err != nil {
		return nil, err
	}

	ttl, err := dl.client.TTL(ctx, dl.key).Result()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"locked": true,
		"value":  value,
		"ttl":    ttl.Seconds(),
		"owner":  value == dl.value,
	}, nil
}

// AutoRefresh 自动刷新
func (dl *DistributedLock) autoRefresh(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		// 默认每1/3过期时间刷新一次
		interval = dl.ttl / 3 
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			refreshed, err := dl.refresh(ctx)
			if err != nil || !refreshed {
				// 刷新失败，可能是锁已过期或被其他进程获取
				return
			}
		}
	}
}

// GetLockManager 获取锁管理器
func (c *Client) getLockManager() *LockManager {
	return getLockManager(c.Rdb)
}

// AcquireLock 获取锁
func (c *Client) AcquireLock(ctx context.Context, key string, ttl time.Duration) (*DistributedLock, bool, error) {
	lockManager := c.getLockManager()
	lock := lockManager.getLock(key, ttl)
	acquired, err := lock.tryLock(ctx)
	return lock, acquired, err
}

// AcquireLockWithTimeout 阻塞获取锁
func (c *Client) AcquireLockWithTimeout(ctx context.Context, key string, ttl, timeout time.Duration) (*DistributedLock, bool, error) {
	lockManager := c.getLockManager()
	lock := lockManager.getLock(key, ttl)
	acquired, err := lock.lock(ctx, timeout)
	return lock, acquired, err
}

// AcquireLockWithAutoRefresh 带自动刷新的锁
func (c *Client) AcquireLockWithAutoRefresh(ctx context.Context, key string, ttl, refreshInterval time.Duration) (*DistributedLock, bool, error) {
	lockManager := c.getLockManager()
	lock := lockManager.getLock(key, ttl)
	acquired, err := lock.tryLock(ctx)
	if err != nil || !acquired {
		return lock, acquired, err
	}

	// 启动自动刷新
	go lock.autoRefresh(ctx, refreshInterval)
	return lock, true, nil
}

// ReleaseLock 释放锁
func (c *Client) ReleaseLock(ctx context.Context, key string) error {
	lockManager := c.getLockManager()
	lock, exists := lockManager.locks[key]
	if !exists {
		return fmt.Errorf("锁不存在")
	}
	return lock.unlock(ctx,lockManager)
}

// GetLockInfo 获取锁信息
func (c *Client) GetLockInfo(ctx context.Context, key string) (map[string]interface{}, error) {
	lockManager := c.getLockManager()
	lock, exists := lockManager.locks[key]
	if !exists {
		return nil, fmt.Errorf("锁不存在")
	}
	return lock.getLockInfo(ctx)
}

//IsLocked 检查锁是否被持有
func (c *Client) IsLocked(ctx context.Context, key string) (bool, error) {
	lockManager := c.getLockManager()
	lock, exists := lockManager.locks[key]
	if !exists {
		return false, fmt.Errorf("锁不存在")
	}
	return lock.isLocked(ctx)
}
