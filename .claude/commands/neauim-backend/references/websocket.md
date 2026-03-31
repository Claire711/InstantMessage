# WebSocket Real-time Communication

## 核心文件
`internal/gateway/handles/chat/ws_manager.go`

## WebSocket Manager 架构

```
Client A ←→ WebSocket Connection ←→ WS Manager ←→ Client B
                                        ↓
                                   Chat gRPC Client
                                        ↓
                                   Chat Service (MongoDB)
```

## 关键组件

### Connection 结构
- `UserID` - 用户标识
- `Conn` - gorilla/websocket 连接
- `Send` - 消息发送通道 (缓冲 1024)
- `isClosed` - 原子标记，防止重复关闭
- `Ctx/Cancel` - 控制读写协程生命周期
- `unregisterOnce` - 确保只注销一次

### WebSocketManager
- `connections` - map[uint64]*Connection (用户ID → 连接)
- `chatClient` - Chat gRPC Client (通过注册中心发现)
- `connectionCount` - 原子计数
- 全局单例 (sync.Once)

## 消息流转

### 在线消息
1. Client A 通过 WebSocket 发送 JSON 消息
2. readLoop 解析消息，调用 SendMessageToUser
3. WS Manager 查找 Client B 的 Connection
4. 写入 Client B 的 Send 通道
5. writeLoop 从 Send 通道读取，推送给客户端
6. 发送成功后，通过 Chat gRPC Client 存储到 MongoDB

### 离线消息
1. Client A 发送消息时，Client B 不在线
2. 通过 Chat gRPC Client 调用 SaveOfflineMessage 存入 MongoDB
3. Client B 上线后 (WebSocket 连接建立)
4. 自动调用 GetOfflineMessages 拉取离线消息
5. 批量推送给 Client B

## 心跳机制
- **Ping 周期**: 9s (`pingPeriod`)
- **Pong 等待**: 10s (`pongWait`)
- **写入超时**: 10s (`writeTimeout`)
- **最大消息**: 1024 bytes (`maxMessageSize`)
- 超时未收到 pong → 断开连接 → 触发 unregister

## 连接生命周期
1. **连接建立**: HTTP Upgrade → 注册到 Manager → 推送离线消息
2. **读循环** (readLoop): 接收客户端消息 → JSON 解析 → 转发/存储
3. **写循环** (writeLoop): 从 Send 通道读取 → 写入 WebSocket + 定时发 Ping
4. **连接关闭**: `sync.Once` 确保只 unregister 一次 → cleanupConnection → 清理资源

## 系统通知
- 文件: `internal/gateway/handles/common/notification.go`
- 好友通知: 申请/同意/拒绝
- 群组通知: 申请加群/同意/拒绝/邀请/同意邀请/拒绝邀请
- 通过 WebSocket Manager 的 SendMessageToUser 推送

## WebSocket 端点
- Path: `/ws/update`
- Port: 8108 (与 HTTP 共用 Gateway)
- 认证: 通过 JWT (连接时验证)
