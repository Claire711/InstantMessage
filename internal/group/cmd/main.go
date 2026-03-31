package main

import (
	groupConf "NeauIM/internal/group/conf"
	"NeauIM/internal/group/service"
	pb "NeauIM/pb/Group"
	log "NeauIM/pkg/log"
	"NeauIM/pkg/grpcrecovery"
	"NeauIM/pkg/mysql"
	"NeauIM/pkg/redis"
	"NeauIM/pkg/registry"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
)

func main() {
	// 初始化配置
	config, err := groupConf.Init()
	if err != nil {
		panic("初始化 Group 配置失败: " + err.Error())
	}

	// 初始化基础设施
	mysql.InitMysqlConf(&config.Mysql)
	redis.InitRedisConf(&config.Redis)

	// 初始化日志
	if err := log.InitLogger("./log", "group", log.OutputToBoth); err != nil {
		panic("初始化log系统失败: " + err.Error())
	}
	if config.Log.Env == "local" {
		defer log.Cleanup()
	}

	// 创建 gRPC Server
	lis, err := net.Listen("tcp", config.GRPC.Addr)
	if err != nil {
		log.Sugar.Fatal("监听gRPC端口失败: ", err)
	}

	s := grpc.NewServer(
		grpc.UnaryInterceptor(grpcrecovery.UnaryServerInterceptor()),
	)
	pb.RegisterGroupServiceServer(s, service.NewService())

	go func() {
		log.Sugar.Infof("Group gRPC 服务启动成功, 监听: %s", config.GRPC.Addr)
		if err := s.Serve(lis); err != nil {
			log.Sugar.Fatal("Group gRPC 服务异常: ", err)
		}
	}()

	// 连接注册中心并注册自己
	regClient, err := registry.NewRegistryClient(config.Registry.Addr)
	if err != nil {
		log.Sugar.Fatal("连接注册中心失败: ", err)
	}
	if err := regClient.Register(config.Service.Name, config.GRPC.Addr); err != nil {
		log.Sugar.Fatal("注册服务失败: ", err)
	}

	// 等待关闭信号
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	<-shutdown

	log.Sugar.Info("正在关闭 Group 服务...")
	_ = regClient.Deregister(config.Service.Name, config.GRPC.Addr)
	_ = regClient.Close()
	s.GracefulStop()
	log.Sugar.Info("Group 服务已关闭")
}
