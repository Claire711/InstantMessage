# Services Detail

## 0. Register Service (`internal/register/`)

### 分层结构
```
internal/register/
├── cmd/main.go                          # 入口: gRPC Server :9100
├── conf/
│   ├── conf.go                          # 配置加载
│   └── config.yaml                      # Redis + gRPC 配置
└── service/service.go                   # RegisterService gRPC 实现
```

### 功能
- **Register**: 注册服务地址到 Redis (`service:{name}` → address, TTL 15s)
- **Deregister**: 从 Redis 删除服务地址
- **Discover**: 查询服务地址
- **Heartbeat**: 续期 Redis Key TTL

---

## 1. User Service (`internal/user/`)

### 分层结构
```
internal/user/
├── cmd/main.go                          # 入口: gRPC Server :9101 + 注册/心跳
├── conf/
│   ├── conf.go                          # 配置加载
│   └── config.yaml                      # MySQL/Redis/Email/gRPC/Registry 配置
├── service/service.go                   # gRPC Server 实现
├── logic/
│   ├── register_and_login/              # 注册与登录
│   ├── common/                          # 用户信息查询
│   ├── friend/                          # 好友管理
│   ├── verifycode/                      # 邮箱验证码
│   └── avatar/                          # 头像上传/获取
└── repo/
    ├── userinfo/                        # MySQL 操作 (GORM)
    └── email/                           # Redis 验证码存储
```

### 功能模块
- **注册/登录**: 邮箱+验证码注册 → 密码登录 → JWT Token
- **验证码**: Redis 存储 (3天TTL)，邮箱发送 (SMTP 126.com)，频率限制
- **好友系统**: 申请/处理好友请求，双向关系，Redis 缓存申请状态
- **头像**: 文件存储 (`../static/avatar`)，Redis 缓存 URL (1h TTL)
- **用户信息**: 查询用户资料、好友列表

---

## 2. Chat Service (`internal/chat/`)

### 分层结构
```
internal/chat/
├── cmd/main.go                          # 入口: gRPC Server :9102 + 注册/心跳
├── conf/
│   ├── conf.go                          # 配置加载
│   └── config.yaml                      # MongoDB/gRPC/Registry 配置
├── service/service.go                   # gRPC Server 实现
├── logic/
│   ├── singlechat/                      # 单聊消息发送
│   └── common/                          # 历史记录、离线消息
└── repo/
    └── message/                         # MongoDB 操作
```

### 功能模块
- **单聊消息**: 发送消息 → MongoDB 持久化 → WebSocket 推送
- **聊天记录**: 分页查询历史消息
- **离线消息**: 用户不在线时存储 → 上线后批量推送

---

## 3. Group Service (`internal/group/`)

### 分层结构
```
internal/group/
├── cmd/main.go                          # 入口: gRPC Server :9103 + 注册/心跳
├── conf/
│   ├── conf.go                          # 配置加载
│   └── config.yaml                      # MySQL/gRPC/Registry 配置
├── service/service.go                   # gRPC Server 实现
├── logic/
│   ├── create_and_delete/               # 创建/删除群组
│   └── handlegroup/                     # 群组成员管理
└── repo/
    └── groupinfo/                       # MySQL 操作 (GORM)
```

### 功能模块
- **群组管理**: 创建群组、获取群信息
- **成员管理**: 申请加群、邀请入群、移除成员
- **权限体系**: owner(2) / admin(1) / member(0)

---

## 4. Gateway (`internal/gateway/`)

### 结构
```
internal/gateway/
├── cmd/main.go                          # 入口: HTTP Server :8108 + 注册中心发现
├── conf/
│   ├── conf.go                          # 配置加载
│   └── config.yaml                      # Registry/Gin/JWT/Log 配置
├── routes/
│   └── common/routemanager.go           # 显式路由注册
├── handles/
│   ├── manager/hanldermanager.go        # Handler 聚合管理
│   ├── user/                            # 用户相关 HTTP Handler
│   ├── chat/
│   │   ├── chat.go                      # 聊天 HTTP Handler
│   │   ├── chat_history.go              # 聊天历史 Handler
│   │   ├── ws_manager.go               # WebSocket 管理器
│   │   ├── ws_upd.go                    # WebSocket 升级 Handler
│   │   └── module.go                    # Message 结构体定义
│   ├── group/                           # 群组 HTTP Handler
│   └── common/notification.go           # 系统通知 (好友/群组)
└── clients/
    ├── common/connmanager.go            # Client 聚合 (接收 RegistryClient)
    ├── user/                            # User gRPC Client
    ├── chat/                            # Chat gRPC Client
    └── group/                           # Group gRPC Client
```

### 职责
- HTTP 路由入口，解析请求参数
- 通过注册中心发现服务，建立 gRPC Client 连接
- 调用 gRPC Client 转发到内部服务
- WebSocket 连接管理和消息分发
- JWT 鉴权和 CORS 中间件
- 系统通知推送 (好友申请、群组操作)

---

## 5. 公共组件

### `conf/conf.go` - 共享配置类型
纯类型定义文件，无 Init() 函数。各服务 import 复用:
- `MysqlConfig`, `RedisConfig`, `MongoDBConfig`, `EmailConfig`
- `GRPCConfig`, `GinConfig`, `LogConfig`, `JwtConfig`

### `pkg/registry/client.go` - 注册中心 Client
所有服务和 Gateway 共用的注册中心客户端:
- `Register(name, addr)` - 注册 + 启动心跳 goroutine
- `Deregister(name, addr)` - 注销 + 停止心跳
- `Discover(name)` - 发现服务地址
- `GetServiceConn(name)` - 获取 gRPC 连接 (带缓存 + 健康检查)
- `InvalidateConn(name)` - 手动失效缓存连接

### `pkg/` 其他工具
- `Jwt/` - JWT 签发和验证
- `middleware/` - Cors + JWT 中间件
- `mysql/`, `mongodb/`, `redis/` - 数据库连接 (sync.Once 单例)
- `email/` - 邮箱发送
- `log/` - Zap 日志封装
- `utils/` - Snowflake ID, 随机字符串
