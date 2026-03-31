package main

import (
	registerConf "NeauIM/internal/register/conf"
	"NeauIM/internal/register/service"
	pb "NeauIM/pb/Register"
	log "NeauIM/pkg/log"
	"NeauIM/pkg/redis"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
)

func main() {
	// 初始化配置
	config, err := registerConf.Init()
	if err != nil {
		panic("初始化注册中心配置失败: " + err.Error())
	}

	// 初始化 Redis
	redis.InitRedisConf(&config.Redis)

	// 初始化日志
	if err := log.InitLogger("./log", "register", log.OutputToBoth); err != nil {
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

	s := grpc.NewServer()
	pb.RegisterRegisterServiceServer(s, service.NewService())

	go func() {
		log.Sugar.Infof("注册中心 gRPC 服务启动成功, 监听: %s", config.GRPC.Addr)
		if err := s.Serve(lis); err != nil {
			log.Sugar.Fatal("注册中心 gRPC 服务异常: ", err)
		}
	}()

	// 等待关闭信号
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	<-shutdown

	log.Sugar.Info("正在关闭注册中心...")
	s.GracefulStop()
	log.Sugar.Info("注册中心已关闭")
}
