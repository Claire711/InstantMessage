# NeauIM Gateway C/S 改造方案（含 HTTP 保留）

## 一、整体架构

```
                    ┌─────────────────────────────────────┐
                    │          Gateway 进程                │
                    │                                     │
  Browser/Postman   │  ┌─────────────────┐               │
  ──── HTTP ──────► │  │  Gin HTTP :8108 │  (保留，测试用) │
                    │  └────────┬────────┘               │
                    │           │                         │
  Desktop/Mobile    │  ┌─────────────────┐               │
  ── gRPC Stream ──►│  │ gRPC Server:8109│  (新增，客户端) │
                    │  └────────┬────────┘               │
                    │           │                         │
                    │  ┌────────▼────────┐               │
                    │  │  共享: Clients  │  (调后端服务)   │
                    │  │  共享: Sessions │  (在线用户表)   │
                    │  └────────┬────────┘               │
                    └───────────┼─────────────────────────┘
                                │ gRPC (不变)
                    ┌───────────▼─────────────────────────┐
                    │   User:9101 / Chat:9102 / Group:9103 │
                    └─────────────────────────────────────┘
```

两个 Server **共享同一套后端 gRPC Client 和 Session Manager**，这意味着：
- HTTP 接口触发的好友申请，能通过 Session Manager 推送通知给 gRPC 客户端（反之亦然）
- 不需要维护两套在线用户表

---

## 二、不动的部分

```
internal/gateway/clients/       ✅ 完全不动（调后端服务的 gRPC Client）
internal/gateway/handles/       ✅ 完全不动（HTTP Handler）
internal/gateway/routes/        ✅ 完全不动（HTTP 路由注册）
pkg/middleware/Cors.go          ✅ 不动（HTTP 仍需要）
pkg/middleware/Jwt.go           ✅ 不动（HTTP 仍需要）
pkg/Jwt/JWT.go                  ✅ 不动（gRPC 侧复用其验证逻辑）
所有业务服务                     ✅ 完全不动
```

---

## 三、新增的部分

```
pb/Gateway/
└── gateway.proto               # 客户端↔Gateway 的通信协议

internal/gateway/
├── session/
│   └── manager.go              # Session 管理（在线用户表 + 消息推送）
├── dispatch/
│   ├── dispatcher.go           # 消息类型分发器（类比 routemanager）
│   ├── handler_user.go         # 用户相关消息处理
│   ├── handler_chat.go         # 聊天相关消息处理
│   ├── handler_group.go        # 群组相关消息处理
│   └── push.go                 # 服务端主动推送逻辑
└── service/
    └── gateway_server.go       # gRPC Service 实现（连接管理主循环）
```

**改动**:
```
internal/gateway/conf/conf.go      # 增加 GrpcConfig 字段
internal/gateway/conf/config.yaml  # 增加 grpc.addr 配置
internal/gateway/cmd/main.go       # 同时启动 HTTP + gRPC 两个 Server
```

---

## 四、通信协议设计（gateway.proto）

**核心思路**: 所有客户端操作都封装为 `ClientMessage`，服务端回复或主动推送为 `ServerMessage`。用 `seq` 序列号配对请求与响应。

```
ClientMessage
├── seq     uint64    客户端自增，用于匹配响应
├── type    MsgType   操作类型（登录/发消息/获取好友列表...）
└── payload bytes     具体请求内容（对应 proto 序列化后的 bytes）

ServerMessage
├── seq     uint64    对应请求的 seq；服务端主动推送时 seq=0
├── type    MsgType   与请求相同的类型
├── code    int32     0=成功，非0=失败
├── msg     string    错误描述
└── payload bytes     具体响应内容
```

**MsgType 枚举**（覆盖现有全部 HTTP 接口 + 推送）:

| 范围 | 类型 | 说明 |
|------|------|------|
| 1-9 | MSG_AUTH, MSG_HEARTBEAT | 连接管理 |
| 101-199 | MSG_LOGIN, MSG_REGISTER, MSG_GET_FRIEND_LIST... | 用户模块 |
| 201-299 | MSG_SEND_MESSAGE, MSG_GET_CHAT_HISTORY | 聊天模块 |
| 301-399 | MSG_CREATE_GROUP, MSG_JOIN_GROUP... | 群组模块 |
| 1001+ | MSG_PUSH_CHAT_MESSAGE, MSG_PUSH_NOTIFICATION... | 服务端推送 |

---

## 五、连接与认证流程

```
场景A — 客户端持有 Token（已登录过）:
  Connect()
    └─► 发 MSG_AUTH { token }
          └─► 验证通过 → Session 绑定 UserID → 推送离线消息
              验证失败 → 响应 code=401 → 客户端跳转登录

场景B — 客户端未登录:
  Connect()
    └─► 发 MSG_GET_VERIFY_CODE / MSG_REGISTER / MSG_LOGIN
          └─► 登录成功 → Session 绑定 UserID → 响应返回 Token
                        （客户端本地持久化 Token 供下次使用）

未认证状态下只允许: MSG_AUTH / MSG_LOGIN / MSG_REGISTER / MSG_GET_VERIFY_CODE / MSG_HEARTBEAT
其他消息类型 → 直接返回 code=401
```

---

## 六、Session Manager 的作用（两侧共享）

```
HTTP 侧触发推送:
  用户A 通过 HTTP POST /users/send_add_friend_application
    → handles/user/friend.go 处理完业务
    → notification.go 调用 SessionManager.Push(用户B的ID, 通知消息)
    → 用户B 的 gRPC 流收到推送

gRPC 侧触发推送:
  用户A 通过 gRPC 发 MSG_SEND_MESSAGE
    → dispatcher 处理
    → push.go 调用 SessionManager.Push(用户B的ID, 新消息)
    → 用户B 的 gRPC 流收到推送
```

现有的 `notification.go` 只需把调用目标从 WebSocket Manager 改为 Session Manager，逻辑不变。

---

## 七、心跳机制

```
客户端每 30s 发: ClientMessage { seq: n, type: MSG_HEARTBEAT }
服务端直接回:   ServerMessage { seq: n, code: 0 }

服务端侧: 记录每个 Session 的最后活跃时间
          定时器每 60s 扫描，超过 90s 无心跳 → 强制断开 → Unregister
```

---

## 八、改动对照表

| 概念 | HTTP 侧（保留） | gRPC C/S 侧（新增） |
|------|----------------|-------------------|
| 路由注册 | routemanager.go（URL路由） | dispatcher.go（MsgType分发） |
| 请求处理 | handles/*/handler.go | dispatch/handler_*.go |
| 实时推送 | 现有 WebSocket Manager | Session Manager（新增，共享） |
| 认证 | JWT Middleware（每请求） | 连接建立时一次认证 |
| 协议 | JSON over HTTP | Protobuf over gRPC Stream |
| 离线消息 | WebSocket 连接时拉取 | gRPC 认证通过后自动推送 |

---

## 九、实施阶段

```
阶段 1 — Proto 定义（1天）
  pb/Gateway/gateway.proto
  覆盖所有现有 API 的 MsgType

阶段 2 — Session Manager（1天）
  internal/gateway/session/manager.go
  替换 notification.go 中的 WebSocket Manager 调用

阶段 3 — Dispatcher + Handlers（3天）
  dispatch/dispatcher.go（框架）
  dispatch/handler_user/chat/group.go（逐个迁移）

阶段 4 — gRPC Service（1天）
  service/gateway_server.go（连接主循环）

阶段 5 — 入口整合（1天）
  cmd/main.go 同时启动 HTTP + gRPC
  conf 增加 grpc.addr 配置

阶段 6 — 测试
  用 Go 写最小测试客户端验证 gRPC 侧
  用 Postman 验证 HTTP 侧不受影响
```
