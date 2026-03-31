package registry

import (
	pb "NeauIM/pb/Register"
	log "NeauIM/pkg/log"
	"context"
	"fmt"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

const (
	heartbeatInterval = 10 * time.Second // 心跳间隔
	dialTimeout       = 5 * time.Second  // 连接超时
)

// RegistryClient 注册中心客户端，供所有服务和 Gateway 使用
type RegistryClient struct {
	client    pb.RegisterServiceClient    // 注册中心 gRPC Client
	conn      *grpc.ClientConn            // 到注册中心的连接
	cancel    context.CancelFunc          // 停止心跳
	connCache map[string]*grpc.ClientConn // 缓存已发现的服务连接
	mu        sync.RWMutex               // 保护 connCache
}

// NewRegistryClient 连接到注册中心，返回 RegistryClient
func NewRegistryClient(registryAddr string) (*RegistryClient, error) {
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                2 * time.Minute,
			Timeout:             10 * time.Second,
			PermitWithoutStream: true,
		}),
	}

	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, registryAddr, opts...)
	if err != nil {
		return nil, fmt.Errorf("连接注册中心 %s 失败: %w", registryAddr, err)
	}

	return &RegistryClient{
		client:    pb.NewRegisterServiceClient(conn),
		conn:      conn,
		connCache: make(map[string]*grpc.ClientConn),
	}, nil
}

// Register 向注册中心注册服务，并启动心跳 goroutine
func (c *RegistryClient) Register(name, addr string) error {
	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	resp, err := c.client.Register(ctx, &pb.ServiceRegisterReq{
		ServiceName: name,
		Address:     addr,
	})
	if err != nil {
		return fmt.Errorf("注册服务 %s 失败: %w", name, err)
	}
	if !resp.Success {
		return fmt.Errorf("注册服务 %s 失败: %s", name, resp.Message)
	}

	log.Sugar.Infof("服务 %s 注册成功, 地址: %s", name, addr)

	// 启动心跳 goroutine
	heartCtx, heartCancel := context.WithCancel(context.Background())
	c.cancel = heartCancel

	go c.heartbeatLoop(heartCtx, name, addr)

	return nil
}

// heartbeatLoop 定时发送心跳续期
func (c *RegistryClient) heartbeatLoop(ctx context.Context, name, addr string) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Sugar.Infof("服务 %s 心跳停止", name)
			return
		case <-ticker.C:
			hbCtx, cancel := context.WithTimeout(ctx, dialTimeout)
			resp, err := c.client.Heartbeat(hbCtx, &pb.HeartbeatReq{
				ServiceName: name,
				Address:     addr,
			})
			cancel()
			if err != nil {
				log.Sugar.Warnf("服务 %s 心跳失败: %v", name, err)
				continue
			}
			if !resp.Success {
				log.Sugar.Warnf("服务 %s 心跳续期失败", name)
			}
		}
	}
}

// Deregister 注销服务并停止心跳
func (c *RegistryClient) Deregister(name, addr string) error {
	// 停止心跳
	if c.cancel != nil {
		c.cancel()
	}

	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	resp, err := c.client.Deregister(ctx, &pb.ServiceDeregisterReq{
		ServiceName: name,
		Address:     addr,
	})
	if err != nil {
		return fmt.Errorf("注销服务 %s 失败: %w", name, err)
	}
	if !resp.Success {
		return fmt.Errorf("注销服务 %s 失败: %s", name, resp.Message)
	}

	log.Sugar.Infof("服务 %s 已注销", name)
	return nil
}

// Discover 从注册中心发现服务地址
func (c *RegistryClient) Discover(name string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	resp, err := c.client.Discover(ctx, &pb.ServiceDiscoverReq{
		ServiceName: name,
	})
	if err != nil {
		return "", fmt.Errorf("发现服务 %s 失败: %w", name, err)
	}
	if !resp.Success {
		return "", fmt.Errorf("服务 %s 未注册: %s", name, resp.Message)
	}

	return resp.Address, nil
}

// GetServiceConn 获取到指定服务的 gRPC 连接 (发现 + 连接，带缓存)
// 如果缓存的连接不可用，会自动清除并重新发现
func (c *RegistryClient) GetServiceConn(serviceName string) (*grpc.ClientConn, error) {
	// 先查缓存
	c.mu.RLock()
	if conn, ok := c.connCache[serviceName]; ok {
		c.mu.RUnlock()
		// 检查连接状态是否健康
		state := conn.GetState()
		if state != connectivity.Shutdown && state != connectivity.TransientFailure {
			return conn, nil
		}
		// 连接已断开，清除缓存重新发现
		log.Sugar.Warnf("服务 %s 连接状态异常(%s)，重新发现", serviceName, state)
		c.invalidateConn(serviceName)
	} else {
		c.mu.RUnlock()
	}

	// 发现服务地址
	addr, err := c.Discover(serviceName)
	if err != nil {
		return nil, err
	}

	// 建立 gRPC 连接
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                2 * time.Minute,
			Timeout:             10 * time.Second,
			PermitWithoutStream: true,
		}),
	}

	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, addr, opts...)
	if err != nil {
		return nil, fmt.Errorf("连接服务 %s (%s) 失败: %w", serviceName, addr, err)
	}

	// 缓存连接
	c.mu.Lock()
	c.connCache[serviceName] = conn
	c.mu.Unlock()

	log.Sugar.Infof("已连接服务 %s, 地址: %s", serviceName, addr)
	return conn, nil
}

// InvalidateConn 清除指定服务的缓存连接，下次调用 GetServiceConn 会重新发现
func (c *RegistryClient) InvalidateConn(serviceName string) {
	c.invalidateConn(serviceName)
}

func (c *RegistryClient) invalidateConn(serviceName string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if conn, ok := c.connCache[serviceName]; ok {
		_ = conn.Close()
		delete(c.connCache, serviceName)
		log.Sugar.Infof("已清除服务 %s 的缓存连接", serviceName)
	}
}

// Close 关闭所有连接
func (c *RegistryClient) Close() error {
	// 停止心跳
	if c.cancel != nil {
		c.cancel()
	}

	// 关闭缓存的服务连接
	c.mu.Lock()
	for name, conn := range c.connCache {
		if err := conn.Close(); err != nil {
			log.Sugar.Warnf("关闭服务 %s 连接失败: %v", name, err)
		}
	}
	c.connCache = make(map[string]*grpc.ClientConn)
	c.mu.Unlock()

	// 关闭到注册中心的连接
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
