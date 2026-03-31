# NeauIM Backend

NeauIM 是一个基于 Go 的即时通讯系统后端，采用多进程微服务架构。
系统由 5 个独立服务组成，通过自研的注册中心实现服务发现，Gateway 作为唯一的 HTTP 入口对外提供 RESTful API 和 WebSocket 连接。

**技术栈**: Go 1.24 · Gin · gRPC/Protobuf · MySQL(GORM) · MongoDB · Redis · WebSocket · JWT · Zap

---

## 架构图

```
                         Client (Browser / App)
                                  │
                          HTTP / WebSocket
                                  │
                                  ▼
                    ┌───────────────────────────┐
                    │      Gateway :8108        │
                    │   Gin HTTP + JWT + CORS   │
                    └─────┬─────┬─────┬────────┘
                          │     │     │
                     gRPC │     │     │ gRPC
                          │     │     │
               ┌──────────┘     │     └──────────┐
               ▼                ▼                ▼
        ┌────────────┐  ┌────────────┐  ┌────────────┐
        │ User :9101 │  │ Chat :9102 │  │Group :9103 │
        │   gRPC     │  │   gRPC     │  │   gRPC     │
        └──────┬─────┘  └──────┬─────┘  └──────┬─────┘
               │               │               │
          MySQL + Redis     MongoDB        MySQL
               │               │               │
               └───── Register/Discover ───────┘
                              │
                              ▼
                    ┌───────────────────┐
                    │  Register :9100   │
                    │  gRPC + Redis     │
                    └───────────────────┘
```

- **Register** — 服务注册中心，Redis 存储服务地址，TTL 15s 自动摘除，10s 心跳续期
- **User / Chat / Group** — 业务服务，启动时向注册中心注册，通过 gRPC 对外暴露接口
- **Gateway** — HTTP 网关，通过注册中心发现业务服务，转发请求到对应的 gRPC 服务

---

## 项目结构

```
backend/
├── build.sh                         # 构建脚本
├── Makefile                         # proto 生成等
├── conf/conf.go                     # 共享配置类型定义
├── pb/                              # Protobuf 定义 + 生成代码
│   ├── Register/
│   ├── User/
│   ├── Chat/
│   ├── Group/
│   └── common/
├── pkg/                             # 公共库
│   ├── registry/client.go           # 注册中心客户端 (所有服务共用)
│   ├── Jwt/                         # JWT 签发/验证
│   ├── middleware/                   # Cors + JWT 中间件
│   ├── mysql/ mongodb/ redis/       # 数据库连接
│   ├── email/                       # 邮件发送
│   ├── log/                         # Zap 日志封装
│   └── utils/                       # Snowflake ID, 工具函数
├── internal/
│   ├── register/                    # 注册中心服务
│   │   ├── cmd/main.go
│   │   ├── conf/
│   │   └── service/
│   ├── user/                        # 用户服务
│   │   ├── cmd/main.go
│   │   ├── conf/
│   │   ├── service/
│   │   ├── logic/                   # 注册登录/好友/验证码/头像
│   │   └── repo/                    # MySQL + Redis
│   ├── chat/                        # 聊天服务
│   │   ├── cmd/main.go
│   │   ├── conf/
│   │   ├── service/
│   │   ├── logic/                   # 单聊/历史记录/离线消息
│   │   └── repo/                    # MongoDB
│   ├── group/                       # 群组服务
│   │   ├── cmd/main.go
│   │   ├── conf/
│   │   ├── service/
│   │   ├── logic/                   # 创建群/成员管理
│   │   └── repo/                    # MySQL
│   └── gateway/                     # HTTP 网关
│       ├── cmd/main.go
│       ├── conf/
│       ├── routes/                  # 显式路由注册
│       ├── handles/                 # HTTP Handler + WebSocket
│       └── clients/                 # gRPC Client (通过注册中心发现)
└── bin/                             # 编译产物
```

---

## 部署

### 前置依赖
- Go 1.24+
- MySQL, MongoDB, Redis 实例
- protoc + protoc-gen-go + protoc-gen-go-grpc (仅开发时)

### 编译

```bash
cd backend

# 编译所有服务
bash build.sh -all

# 编译指定服务
bash build.sh -gateway
bash build.sh -user -chat

# 产物在 bin/ 目录下
ls bin/
# → gateway  register  user  chat  group
```

### 启动顺序

```bash
# 1. 先启动注册中心
./bin/register

# 2. 启动业务服务 (顺序无关，可并行)
./bin/user
./bin/chat
./bin/group

# 3. 最后启动网关
./bin/gateway
```

开发时可用 `go run` 直接运行:

```bash
go run internal/register/cmd/main.go
go run internal/user/cmd/main.go
go run internal/chat/cmd/main.go
go run internal/group/cmd/main.go
go run internal/gateway/cmd/main.go
```

### 端口分配

| 服务 | 端口 | 协议 |
|------|------|------|
| Register | 9100 | gRPC |
| User | 9101 | gRPC |
| Chat | 9102 | gRPC |
| Group | 9103 | gRPC |
| Gateway | 8108 | HTTP / WebSocket |

### Protobuf 生成

```bash
make proto MODULE=Register
make proto MODULE=User
make proto MODULE=Chat
make proto MODULE=Group
```

---

## 业务流程

### 用户注册登录

```
Client                Gateway              User Service           Redis / MySQL
  │                      │                      │                      │
  │  GET /users/getVerifyCode                   │                      │
  │─────────────────────►│─── gRPC ────────────►│                      │
  │                      │                      │── 生成验证码 ────────►│ SET code TTL=3d
  │                      │                      │── 发送邮件            │
  │◄─────────────────────│◄─────────────────────│                      │
  │                      │                      │                      │
  │  POST /users/register (email+code+password) │                      │
  │─────────────────────►│─── gRPC ────────────►│                      │
  │                      │                      │── 校验验证码 ────────►│ GET code
  │                      │                      │── 创建用户 ──────────►│ INSERT user_info
  │◄─────────────────────│◄─────────────────────│                      │
  │                      │                      │                      │
  │  POST /users/login (email+password)         │                      │
  │─────────────────────►│─── gRPC ────────────►│                      │
  │                      │                      │── 验证密码 ──────────►│ SELECT user_info
  │◄── JWT Token ────────│◄─────────────────────│                      │
```

### 实时聊天 (WebSocket)

```
Client A              Gateway (WS Manager)              Chat Service        Client B
  │                         │                                │                  │
  │  WS /ws/update          │                                │                  │
  │────────────────────────►│ register(A)                    │                  │
  │                         │── 拉取离线消息 ── gRPC ───────►│                  │
  │◄── 离线消息推送 ────────│◄───────────────────────────────│                  │
  │                         │                                │                  │
  │  发送消息 {to: B}       │                                │                  │
  │────────────────────────►│                                │                  │
  │                         │── B 在线? ──► 是              │                  │
  │                         │────────────────────────────────────────────────►  │
  │                         │                                │    ◄── 收到消息  │
  │                         │── 存储消息 ── gRPC ───────────►│                  │
  │                         │                                │── MongoDB INSERT │
  │                         │                                │                  │
  │  发送消息 {to: C}       │                                │                  │
  │────────────────────────►│                                │                  │
  │                         │── C 在线? ──► 否              │                  │
  │                         │── 存离线消息 ── gRPC ─────────►│                  │
  │                         │                                │── MongoDB INSERT │
  │◄── "消息已存储" ────────│                                │  (is_offline=true)
```

### 好友系统

```
Client A              Gateway              User Service           MySQL
  │                      │                      │                   │
  │  POST /users/send_add_friend_application    │                   │
  │─────────────────────►│─── gRPC ────────────►│                   │
  │                      │                      │── INSERT ─────────►│ user_friend (status=0)
  │                      │◄─────────────────────│                   │
  │                      │── WebSocket 通知 B ──►                   │
  │                      │                      │                   │
  │  (B) POST /users/handle_friend_application  │                   │
  │─────────────────────►│─── gRPC ────────────►│                   │
  │                      │                      │── UPDATE ─────────►│ status=1 (双向)
  │                      │◄─────────────────────│                   │
  │                      │── WebSocket 通知 A ──►                   │
```

### 群组管理

```
Client                Gateway              Group Service          MySQL
  │                      │                      │                   │
  │  POST /group/create  │                      │                   │
  │─────────────────────►│─── gRPC ────────────►│                   │
  │                      │                      │── INSERT ─────────►│ group_info
  │                      │                      │── INSERT ─────────►│ group_member (role=owner)
  │◄─────────────────────│◄─────────────────────│                   │
  │                      │                      │                   │
  │  POST /group/join    │                      │                   │
  │─────────────────────►│─── gRPC ────────────►│                   │
  │                      │                      │── 检查权限         │
  │                      │◄─────────────────────│                   │
  │                      │── WebSocket 通知群主 ►│                   │
  │                      │                      │                   │
  │  POST /group/handle_join (approve)          │                   │
  │─────────────────────►│─── gRPC ────────────►│                   │
  │                      │                      │── INSERT ─────────►│ group_member (role=member)
  │◄─────────────────────│◄─────────────────────│                   │
```
