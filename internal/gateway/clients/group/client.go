package group

import (
	pb "NeauIM/pb/Group"
	"NeauIM/pkg/registry"
	"sync"
	"time"
)

const requestTimeout = 10 * time.Second

// Client Group服务客户端，通过注册中心发现并连接服务
type Client struct {
	regClient     *registry.RegistryClient
	serviceName   string
	serviceClient pb.GroupServiceClient
	mu            sync.Mutex
}

// NewClient 创建新的Group客户端
func NewClient(regClient *registry.RegistryClient) *Client {
	return &Client{
		regClient:   regClient,
		serviceName: "group",
	}
}

// getServiceClient 通过注册中心获取 gRPC 客户端
func (c *Client) getServiceClient() (pb.GroupServiceClient, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.serviceClient != nil {
		return c.serviceClient, nil
	}

	conn, err := c.regClient.GetServiceConn(c.serviceName)
	if err != nil {
		return nil, err
	}

	c.serviceClient = pb.NewGroupServiceClient(conn)
	return c.serviceClient, nil
}

// ResetOnConnError 连接失败时清除缓存，下次调用会重新发现服务
func (c *Client) ResetOnConnError() {
	c.mu.Lock()
	c.serviceClient = nil
	c.mu.Unlock()
	c.regClient.InvalidateConn(c.serviceName)
}
