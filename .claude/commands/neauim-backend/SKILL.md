# NeauIM Backend — Microservice Skill

> Go 微服务 IM 系统。5 个独立进程，自研注册中心，gRPC 内部通信，Gin HTTP 网关。

---

## 0. 核心心智模型

```
请求生命周期 (一条消息从浏览器到数据库):

Browser → HTTP/WS :8108
  → Gateway (Gin + JWT + CORS)
    → gRPC Client (通过 Registry 发现地址)
      → 业务 Service (User:9101 / Chat:9102 / Group:9103)
        → Logic Layer (业务规则)
          → Repo Layer (MySQL / MongoDB / Redis)

服务发现:
  每个业务服务启动 → Register gRPC :9100 → Redis SET service:{name} addr TTL=15s
  Gateway 需要调用 → Discover → 拿到地址 → gRPC Dial → 缓存连接
```

**黄金法则**: Gateway 只做路由转发和 WebSocket 管理，**零业务逻辑**。所有业务判断都在 Service 的 Logic 层。
**bug修复规则**:不影响其他功能正常使用的情况下去修复，修复完去自测修复后功能是否正常，修复后的bug记录在docs下的bug记录md中，需记录问题，原因，修复方式。
---

## 1. 项目结构速查

```
backend/
├── build.sh                        # bash build.sh -all → bin/
├── conf/conf.go                    # 共享配置类型 (纯 struct，无 Init)
├── pb/                             # Protobuf 定义 + 生成代码
│   ├── Register/ User/ Chat/ Group/ common/
├── pkg/                            # 公共库 (所有服务共用)
│   ├── registry/client.go          # 注册中心客户端 ★核心
│   ├── Jwt/ middleware/ mysql/ mongodb/ redis/ email/ log/ utils/
├── internal/                       # 5 个独立服务
│   ├── register/                   # 注册中心 :9100
│   ├── user/                       # 用户服务 :9101
│   ├── chat/                       # 聊天服务 :9102
│   ├── group/                      # 群组服务 :9103
│   └── gateway/                    # HTTP 网关 :8108
└── bin/                            # 编译产物 + log/
```

### 业务服务内部分层 (user/chat/group)
```
internal/<service>/
├── cmd/main.go      # 入口: gRPC Server + 向注册中心注册 + 心跳 goroutine
├── conf/            # config.yaml + conf.go (runtime.Caller 加载)
├── service/         # gRPC Handler: 拆解 protobuf → 调用 logic
├── logic/           # 业务规则: 判断、校验、编排多个 repo 调用
└── repo/            # 数据库 CRUD: 一个 repo 对应一张表/集合
```

### Gateway 内部结构
```
internal/gateway/
├── cmd/main.go                     # HTTP Server + Registry Client
├── conf/                           # config.yaml (registry + gin + jwt)
├── routes/common/routemanager.go   # 显式路由注册 ★所有路由在此
├── handles/                        # HTTP Handler (解析参数 → 调 client)
│   ├── manager/hanldermanager.go   # Handler 聚合
│   ├── user/ chat/ group/          # 各模块 handler
│   └── common/notification.go      # 系统通知 (WebSocket 推送)
└── clients/                        # gRPC Client (通过注册中心发现)
    ├── common/connmanager.go       # Client 聚合
    └── user/ chat/ group/          # 各模块 client
```

---

## 2. 架构约束 & 不变量

以下是当前架构的硬性约束，修改任何代码时必须遵守:

| # | 约束 | 原因 |
|---|------|------|
| 1 | Gateway **不直接**访问数据库 | 它只转发 gRPC 请求 |
| 2 | 业务服务之间**不互相调用** | 避免级联依赖，当前 user/chat/group 彼此独立 |
| 3 | 所有跨服务通信走 **gRPC + Protobuf** | 类型安全、高性能 |
| 4 | 路由在 `routemanager.go` **显式注册** | 不用反射/注解扫描，部署为二进制后可靠 |
| 5 | 配置用 `runtime.Caller(0)` 定位 | 每个服务独立 config.yaml，不依赖工作目录 |
| 6 | 数据库连接用 `sync.Once` 单例 | 全局一个连接池，pkg/mysql、pkg/mongodb、pkg/redis |
| 7 | 注册中心是**唯一的服务发现方式** | 不允许硬编码服务地址 |

---

## 3. 代码约定 & 模式

### 3.1 错误处理
```go
// gRPC Client 层: 调用失败 → 重置连接缓存 → 返回错误
resp, err := client.SomeMethod(ctx, req)
if err != nil {
    c.ResetOnConnError()       // 清除 Client 层 + Registry 层缓存
    return nil, err            // ★ 必须 return，否则 resp 为 nil 导致 panic
}

// HTTP Handler 层: 统一错误响应格式
c.JSON(http.StatusOK, gin.H{"code": resp.Status.Code, "msg": resp.Status.Message})
```

### 3.2 两层连接缓存
```
Layer 1 - Registry (pkg/registry/client.go)
  connCache map[string]*grpc.ClientConn
  检查 connectivity.State → Shutdown/TransientFailure 自动失效
  InvalidateConn(name) 手动失效

Layer 2 - Client (internal/gateway/clients/*/client.go)
  serviceClient pb.XxxServiceClient (lazy init, mutex 保护)
  ResetOnConnError() → 清 serviceClient + 调 InvalidateConn
```
**规则**: gRPC 调用出错时，**必须**调 `ResetOnConnError()`，否则缓存永远指向死连接。

### 3.3 配置加载模式
```go
// 每个服务 conf/conf.go 的标准写法:
func Init() (*Config, error) {
    _, filename, _, _ := runtime.Caller(0)
    dir := filepath.Dir(filename)
    data, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
    // yaml.Unmarshal → Config struct
}
```

### 3.4 服务入口模式 (cmd/main.go)
```go
// 业务服务标准入口:
func main() {
    config := conf.Init()
    log.InitLogger("./", log.OutputToBoth)
    // 1. 初始化数据库连接
    // 2. 创建 repo → logic → service (依赖注入)
    // 3. 启动 gRPC Server
    // 4. 注册到注册中心 + 心跳
    // 5. 监听 SIGINT/SIGTERM → Deregister → GracefulStop
}
```

### 3.5 Protobuf 约定
- 每个服务的 proto 文件在 `pb/<Service>/`
- 公共枚举 (StatusCode) 在 `pb/common/common.proto`
- 生成: `make proto MODULE=<Service>`
- Request/Response 命名: `<Method>Req` / `<Method>Resp`
- 所有 Response 包含 `common.StatusCode` 状态码

---

## 4. 决策框架

### 新功能放在哪个服务?
```
问: 这个功能操作的核心数据是什么?
  → 用户/好友/头像/验证码相关 → User Service
  → 消息/聊天记录/离线消息相关 → Chat Service
  → 群组/群成员/群权限相关    → Group Service
  → 纯路由/鉴权/WebSocket    → Gateway (但不含业务逻辑)
```

### 何时拆分新服务 vs 在现有服务扩展?
```
在现有服务扩展 (默认选择):
  - 数据模型与现有服务强耦合 (如: 好友申请用到 user_info 表)
  - 不需要独立扩缩容
  - 操作的是同一个数据库

拆分新服务 (需充分理由):
  - 完全独立的数据存储 (如: 文件服务用 OSS)
  - 需要独立扩缩容 (如: 推送服务高并发)
  - 不同的技术栈或资源需求
  - 与现有服务零数据耦合
```

### 同步 (gRPC) vs 异步 (消息队列)?
```
当前架构全部同步 gRPC。引入异步的信号:
  - 调用方不需要等结果 (如: 日志上报、统计埋点)
  - 需要削峰填谷 (如: 大量消息并发写入)
  - 跨服务最终一致性 (如: 用户注销后清理所有服务数据)
目前规模下同步 gRPC 足够，不要过早引入消息队列。
```

---

## 5. 常见操作 Workflow

### 5.1 新增一个 API 端点 (最常见)

以"添加 获取群成员列表 接口"为例，完整链路:

```
Step 1 — Protobuf 定义
  编辑 pb/Group/group.proto
    → 添加 rpc GetGroupMembers(GetGroupMembersReq) returns (GetGroupMembersResp)
    → 定义 Request/Response message
  运行 make proto MODULE=Group

Step 2 — Repo 层 (数据库查询)
  新建或编辑 internal/group/repo/groupinfo/impl.go
    → func (r *Repo) GetGroupMembers(groupID uint64) ([]GroupMember, error)

Step 3 — Logic 层 (业务规则)
  新建或编辑 internal/group/logic/handlegroup/impl.go
    → func (l *Logic) GetGroupMembers(groupID uint64) ([]*pb.Member, error)
    → 调用 repo，组装 protobuf 响应

Step 4 — Service 层 (gRPC Handler)
  编辑 internal/group/service/service.go
    → func (s *Service) GetGroupMembers(ctx, req) (*pb.GetGroupMembersResp, error)
    → 调用 logic 方法

Step 5 — Gateway Client
  新建 internal/gateway/clients/group/get_members.go
    → func (c *Client) GetGroupMembers(groupID uint64) (*pb.GetGroupMembersResp, error)
    → 调用 gRPC client + ResetOnConnError 错误处理

Step 6 — Gateway Handler
  编辑 internal/gateway/handles/group/group.go 或新建文件
    → func (h *Handler) GetGroupMembers(c *gin.Context)
    → 参数解析 → 调 client → JSON 响应

Step 7 — 路由注册
  编辑 internal/gateway/routes/common/routemanager.go
    → group.GET("/members", handler.Group.GetGroupMembers)

Step 8 — 验证
  go build ./... 确认编译通过
```

### 5.2 新增一个独立服务

```
Step 1 — 创建目录结构
  internal/<service>/
  ├── cmd/main.go
  ├── conf/conf.go + config.yaml
  ├── service/service.go
  ├── logic/<module>/api.go + impl.go
  └── repo/<module>/api.go + impl.go + module.go

Step 2 — Protobuf
  pb/<Service>/<service>.proto → make proto MODULE=<Service>

Step 3 — 注册中心
  在 cmd/main.go 中: registry.Register(name, addr) + 心跳 + 优雅关闭

Step 4 — Gateway 接入
  clients/<service>/client.go → handles/<service>/handler.go → routemanager.go
  connmanager.go 新增字段

Step 5 — 构建
  build.sh 的 SERVICES 数组添加新服务
  端口分配: 递增 (当前到 9103，下一个 9104)
```

### 5.3 修改 Protobuf 字段

```
1. 编辑 .proto 文件
2. make proto MODULE=<Service> 重新生成
3. 检查所有调用方 (service/ + gateway/clients/) 的编译错误
4. 注意: 新增字段向后兼容，删除/重命名字段是破坏性变更
```

---

## 6. 质量检查清单

每次修改代码后，按此清单自查:

### 编译 & 基本正确性
- [ ] `go build ./...` 零错误
- [ ] gRPC 调用失败后有 `return` (防 nil resp panic)
- [ ] gRPC 调用失败后调了 `ResetOnConnError()` (防缓存失效)
- [ ] 新路由已加入 `routemanager.go`
- [ ] 公开接口已加入 JWT `skipPaths`

### 微服务特有
- [ ] 没有从 Gateway 直接访问数据库
- [ ] 没有服务间直接调用 (只通过 Gateway 编排)
- [ ] 新服务在 `build.sh` 中注册
- [ ] Protobuf 变更重新生成了 pb.go
- [ ] 配置敏感信息 (密码/密钥) 不在代码中硬编码

### 连接 & 资源
- [ ] 数据库连接使用 `sync.Once` (不要每次请求新建连接)
- [ ] 新 goroutine 有退出机制 (context cancel / signal)
- [ ] 文件句柄、连接等资源有 defer close

---

## 7. 已知陷阱 & 反模式

| 陷阱 | 后果 | 正确做法 |
|------|------|---------|
| gRPC 调用失败后不 return | `resp` 为 nil，访问字段 panic | 必须 `return "", err` |
| gRPC 调用失败后不 ResetOnConnError | 连接缓存指向死地址，所有后续请求失败 | 调用 `c.ResetOnConnError()` |
| 在 Gateway 中写业务判断 | 违反分层，逻辑分散难维护 | 业务逻辑放 Logic 层 |
| 用反射/注释扫描注册路由 | 编译为二进制后无源码，路由失效 | 显式注册 |
| 硬编码服务地址 | 服务地址变更需改代码重编译 | 通过注册中心 Discover |
| config.yaml 用相对路径加载 | 换个目录运行就找不到配置 | `runtime.Caller(0)` |
| 每次请求新建数据库连接 | 连接泄漏，性能灾难 | `sync.Once` 单例 |
| WebSocket 连接关闭不用 sync.Once | 并发 close panic | `unregisterOnce.Do()` |

---

## 8. 参考文档索引

详细信息按需加载 `neauim-backend/references/` 下的文件:

| 文件 | 内容 |
|------|------|
| [architecture.md](references/architecture.md) | 完整架构图、分层设计、设计模式详解 |
| [services.md](references/services.md) | 5 个服务的目录结构、功能模块、关键文件 |
| [database.md](references/database.md) | MySQL 表结构、MongoDB 集合、Redis Key 设计 |
| [api.md](references/api.md) | 全部 HTTP 路由表 + gRPC Protobuf 接口定义 |
| [config.md](references/config.md) | 各服务配置文件结构、端口分配、JWT 配置 |
| [websocket.md](references/websocket.md) | WebSocket 管理器、消息流转、心跳、离线消息 |
