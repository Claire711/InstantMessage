package service

import (
	pb "NeauIM/pb/Register"
	"NeauIM/pkg/redis"
	"context"
	"fmt"
	"time"
)

const (
	serviceKeyPrefix = "service:"
	serviceTTL       = 15 * time.Second
)

type Service struct {
	pb.UnimplementedRegisterServiceServer
}

func NewService() *Service {
	return &Service{}
}

// Register 服务注册: SET service:{name} address EX 15
func (s *Service) Register(ctx context.Context, req *pb.ServiceRegisterReq) (*pb.ServiceRegisterResp, error) {
	key := serviceKeyPrefix + req.ServiceName
	err := redis.Instance().Rdb.Set(ctx, key, req.Address, serviceTTL).Err()
	if err != nil {
		return &pb.ServiceRegisterResp{
			Success: false,
			Message: fmt.Sprintf("注册服务失败: %v", err),
		}, nil
	}
	return &pb.ServiceRegisterResp{
		Success: true,
		Message: fmt.Sprintf("服务 %s 注册成功, 地址: %s", req.ServiceName, req.Address),
	}, nil
}

// Deregister 服务注销: DEL service:{name}
func (s *Service) Deregister(ctx context.Context, req *pb.ServiceDeregisterReq) (*pb.ServiceDeregisterResp, error) {
	key := serviceKeyPrefix + req.ServiceName
	err := redis.Instance().Rdb.Del(ctx, key).Err()
	if err != nil {
		return &pb.ServiceDeregisterResp{
			Success: false,
			Message: fmt.Sprintf("注销服务失败: %v", err),
		}, nil
	}
	return &pb.ServiceDeregisterResp{
		Success: true,
		Message: fmt.Sprintf("服务 %s 已注销", req.ServiceName),
	}, nil
}

// Discover 服务发现: GET service:{name}
func (s *Service) Discover(ctx context.Context, req *pb.ServiceDiscoverReq) (*pb.ServiceDiscoverResp, error) {
	key := serviceKeyPrefix + req.ServiceName
	rdb := redis.Instance()
	addr, err := rdb.Rdb.Get(ctx, key).Result()
	if err == rdb.Nil {
		return &pb.ServiceDiscoverResp{
			Success: false,
			Message: fmt.Sprintf("服务 %s 未注册", req.ServiceName),
		}, nil
	}
	if err != nil {
		return &pb.ServiceDiscoverResp{
			Success: false,
			Message: fmt.Sprintf("查询服务失败: %v", err),
		}, nil
	}
	return &pb.ServiceDiscoverResp{
		Success: true,
		Address: addr,
	}, nil
}

// Heartbeat 心跳续期: SET service:{name} address EX 15
func (s *Service) Heartbeat(ctx context.Context, req *pb.HeartbeatReq) (*pb.HeartbeatResp, error) {
	key := serviceKeyPrefix + req.ServiceName
	err := redis.Instance().Rdb.Set(ctx, key, req.Address, serviceTTL).Err()
	if err != nil {
		return &pb.HeartbeatResp{Success: false}, nil
	}
	return &pb.HeartbeatResp{Success: true}, nil
}
