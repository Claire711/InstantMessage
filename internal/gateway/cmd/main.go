package main

import (
	gatewayConf "NeauIM/internal/gateway/conf"
	clientsCommon "NeauIM/internal/gateway/clients/common"
	handlesCommon "NeauIM/internal/gateway/handles/manager"
	routesCommon "NeauIM/internal/gateway/routes/common"
	jwt "NeauIM/pkg/Jwt"
	log "NeauIM/pkg/log"
	"NeauIM/pkg/registry"
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	config, err := gatewayConf.Init()
	if err != nil {
		panic("初始化 Gateway 配置失败: " + err.Error())
	}

	// 初始化 JWT 和日志
	jwt.InitJwtConf(&config.Jwt)
	if err := log.InitLogger("./log", "gateway", log.OutputToBoth); err != nil {
		panic("初始化log系统失败: " + err.Error())
	}
	if config.Log.Env == "local" {
		defer log.Cleanup()
	}

	// 连接注册中心
	regClient, err := registry.NewRegistryClient(config.Registry.Addr)
	if err != nil {
		log.Sugar.Fatal("连接注册中心失败: ", err)
	}

	// 初始化客户端 (通过注册中心发现服务)
	client := clientsCommon.NewClients(regClient)

	// 初始化Handler
	handler := handlesCommon.NewHandlers(client)

	// 初始化路由
	r := gin.Default()
	routesCommon.SetupRoutes(handler, r)

	// 启动HTTP服务器
	ginAddr := config.Gin.Addr
	httpServer := &http.Server{
		Addr:    ginAddr,
		Handler: r,
	}
	go func() {
		log.Sugar.Infof("Gateway HTTP 服务启动成功, 监听: %s", ginAddr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Sugar.Fatal("HTTP服务器异常关闭: ", err)
		}
	}()

	// 等待关闭信号
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	<-shutdown

	log.Sugar.Info("正在关闭 Gateway...")

	// 优雅关闭HTTP服务器
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Sugar.Error("HTTP服务关闭失败: ", err)
	}

	// 关闭注册中心客户端
	_ = regClient.Close()

	log.Sugar.Info("Gateway 已关闭")
}
