# Architecture & Patterns

## 整体架构: 多进程微服务 + 服务发现

```
                    ┌─────────────────────┐
                    │  Register Service   │
                    │  gRPC :9100         │
                    │  (Redis backend)    │
                    └──────┬──────────────┘
           Register/       │          Discover
           Heartbeat       │
    ┌──────────┬───────────┼───────────┐
    │          │           │           │
 User:9101  Chat:9102  Group:9103  Gateway:8108
 (gRPC)     (gRPC)     (gRPC)     (HTTP→gRPC)
```

### 启动顺序
```bash
go run internal/register/cmd/main.go  # 1. 注册中心 gRPC :9100
go run internal/user/cmd/main.go      # 2. User gRPC :9101
go run internal/chat/cmd/main.go      #    Chat gRPC :9102
go run internal/group/cmd/main.go     #    Group gRPC :9103
go run internal/gateway/cmd/main.go   # 3. Gateway HTTP :8108
```

### 构建
```bash
cd backend && bash build.sh -all    # 编译所有服务 → bin/
bash build.sh -user -chat           # 编译指定服务
```

## 分层设计 (每个业务 Service 的内部结构)

```
internal/<service>/
├── cmd/main.go      → 独立进程入口 (gRPC Server + 注册中心注册 + 心跳)
├── conf/            → 服务独立配置 (config.yaml + conf.go)
├── service/         → gRPC Server 实现 (接收 RPC 请求，调用 logic)
├── logic/           → 业务逻辑层 (核心处理逻辑)
└── repo/            → 数据访问层 (数据库操作，Repository Pattern)
```

## 关键设计模式

### 1. 服务注册与发现 (Registry Center)
- 文件: `internal/register/service/service.go`, `pkg/registry/client.go`
- 注册中心本身是独立 gRPC 服务，使用 Redis 存储服务地址
- 各服务启动时调用 `Register(name, addr)`，10s 心跳续期，TTL 15s
- Gateway 通过 `Discover(name)` 发现服务地址，`GetServiceConn(name)` 获取 gRPC 连接
- 连接健康检查: `GetServiceConn` 检查 `connectivity.State`，异常时自动重连

### 2. 显式路由注册
- 文件: `internal/gateway/routes/common/routemanager.go`
- 手动注册所有 Gin 路由，不使用反射或注释扫描
- 路由按模块分组: `/users/*`, `/group/*`, `/chat/*`, `/ws/*`

### 3. Singleton 单例模式
- MySQL/MongoDB/Redis 连接: `sync.Once` 确保全局单实例
- WebSocket Manager: `sync.Once` 全局单例
- gRPC Client: 缓存在 Client 结构体中 (lazy init)

### 4. Gateway → gRPC Client 调用链
```
HTTP Handler (internal/gateway/handles/)
  → gRPC Client (internal/gateway/clients/)
    → Registry Discover + gRPC Dial
      → 业务服务 gRPC Server (internal/*/service/)
        → Logic Layer (internal/*/logic/)
          → Repository Layer (internal/*/repo/)
```

### 5. 两层连接缓存
- **Registry 层** (`pkg/registry/client.go`): `connCache map[string]*grpc.ClientConn`
  - 缓存到各服务的 gRPC 连接，检查 `connectivity.State` 自动失效
- **Client 层** (`internal/gateway/clients/*/client.go`): `serviceClient` 字段
  - 缓存 pb.XxxServiceClient，通过 `ResetOnConnError()` 手动失效
  - 失效时同时调用 `regClient.InvalidateConn()` 清除 Registry 层缓存

### 6. 依赖注入
- Service 层通过构造函数注入 Logic 依赖
- Logic 层通过构造函数注入 Repo 依赖

### 7. 优雅关闭
- 各服务 `cmd/main.go` 使用 `os.Signal` 捕获 SIGINT/SIGTERM
- 业务服务: Deregister → gRPC GracefulStop → DB Close
- Gateway: HTTP Server Shutdown → Registry Client Close
