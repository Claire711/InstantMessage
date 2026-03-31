# Bug 记录

---

## [2026-03-02] Group 服务启动 panic：Redis 配置未初始化

### 现象

启动 `./group` 二进制时立即 panic：

```
panic: interface conversion: interface {} is nil, not *conf.RedisConfig

goroutine 1 [running]:
NeauIM/pkg/redis.GetRedisConfig(...)
    /home/liyan/codes/neauim/backend/pkg/redis/redis.go:29
NeauIM/pkg/redis.initRedis.func1()
    /home/liyan/codes/neauim/backend/pkg/redis/redis.go:35
...
NeauIM/internal/group/repo/groupinfo.newGroupInfoRepo()
    /home/liyan/codes/neauim/backend/internal/group/repo/groupinfo/impl.go:22
```

### 根因

`pkg/redis` 包使用 `atomic.Value` 存储 Redis 配置，需要在服务启动时显式调用 `redis.InitRedisConf()` 完成注入。Group 服务在新增 Redis 依赖（`groupinfo` repo 使用了 Redis）时，漏掉了以下三处配置：

1. `internal/group/conf/conf.go` — `Config` 结构体缺少 `Redis conf.RedisConfig` 字段
2. `internal/group/conf/config.yaml` — 缺少 `redis` 配置块
3. `internal/group/cmd/main.go` — 未调用 `redis.InitRedisConf(&config.Redis)`

### 修复方式

**`internal/group/conf/conf.go`** — 添加 Redis 字段：

```go
type Config struct {
    ...
    Redis    conf.RedisConfig `yaml:"redis"`
    ...
}
```

**`internal/group/conf/config.yaml`** — 添加 Redis 配置：

```yaml
redis:
  addr: "127.0.0.1:6379"
  password: "Ly927927."
  db: 0
  pool_size: 10
```

**`internal/group/cmd/main.go`** — 初始化时调用：

```go
mysql.InitMysqlConf(&config.Mysql)
redis.InitRedisConf(&config.Redis)  // 新增
```

### 预防建议

新增微服务对某个基础设施包（mysql/redis/mongodb）的依赖时，需同步检查三处：
1. 服务 `conf.go` 的 Config 结构体是否包含对应配置字段
2. `config.yaml` 是否有对应配置块
3. `cmd/main.go` 是否调用了对应的 `Init*Conf()` 函数

---

## [2026-03-02] WebSocket 无法在浏览器端设置 Authorization Header

### 现象

浏览器标准 `WebSocket` API 不支持设置自定义请求头（如 `Authorization`），导致后端
`/ws/update` 在升级前读取 `c.GetHeader("Authorization")` 时得到空字符串，连接被拒绝（400）。

### 根因

`internal/gateway/handles/chat/ws_upd.go` 仅从 HTTP Header 读取 token，但浏览器
`new WebSocket(url)` 握手时不允许附带自定义 Header（浏览器安全限制）。

### 修复方式

**`internal/gateway/handles/chat/ws_upd.go`** — 增加 query param 回退：

```go
token := c.GetHeader("Authorization")
if token == "" {
    token = c.Query("token")  // 浏览器 WebSocket 从 query 传入
}
```

前端连接时：`ws://host/ws/update?token=<jwt>`

### 预防建议

设计 WebSocket 认证时，应同时支持 Header（服务端间调用）和 URL query param（浏览器）两种方式。

---

## [2026-03-02] gRPC 连接死亡后缓存不清除 + keepalive 频率过高

### 现象

Gateway 调用 User 服务 `GetVerifyCode` 持续返回 500，日志报：

```
rpc error: code = Unknown desc = EOF
```

随后收到：

```
Client received GoAway with error code ENHANCE_YOUR_CALM and debug data equal to ASCII "too_many_pings"
```

### 根因

两个独立缺陷叠加：

**缺陷 1 — 所有 gateway client 方法缺少 `ResetOnConnError()`**

user/chat/group 全部 client 方法在 gRPC 调用失败后只记录日志并 return，未调 `c.ResetOnConnError()`。导致死连接留在缓存，后续请求复用死连接，持续返回 EOF。

**缺陷 2 — keepalive ping 间隔过短**

`pkg/registry/client.go` 两处设置 `Time: 30 * time.Second, PermitWithoutStream: true`，空闲时每 30s ping 一次。gRPC server 默认 `MinTime = 5 分钟`，服务端发 GoAway ENHANCE_YOUR_CALM 关闭连接，触发缺陷 1。

### 修复方式

**`pkg/registry/client.go`** — keepalive 间隔改为 2 分钟（两处均改）：

```go
Time: 2 * time.Minute,  // 原 30s
```

**所有 gateway client 方法** — gRPC 调用失败后补充 `c.ResetOnConnError()`，涉及 `clients/user/`、`clients/chat/`、`clients/group/` 共 14 处。

### 预防建议

新增任何 gateway client 方法时，**必须**在 gRPC 调用失败的 `return` 前调 `c.ResetOnConnError()`，否则死连接会被永久缓存，导致雪崩式 EOF 错误。

---

## [2026-03-02] gRPC Server 缺少 panic recovery，handler 崩溃导致 EOF

### 现象

修复 keepalive 和 ResetOnConnError 后，GetVerifyCode 仍然返回 `rpc error: code = Unknown desc = EOF`。Gateway 日志无有用信息，User 服务端也没有输出 panic 堆栈（因为 goroutine 直接挂掉）。

### 根因

`grpc.NewServer()` 没有添加任何 interceptor。grpc-go **不内置 panic recovery**，当 RPC handler 中发生 panic 时（如 Redis 连接失败、SMTP 异常等），goroutine 直接崩溃，HTTP/2 流被中断，客户端收到 EOF 而非有意义的错误信息。

### 修复方式

新建 `pkg/grpcrecovery/recovery.go`，实现 `UnaryServerInterceptor()`，在 `defer recover()` 中捕获 panic 并：
1. 打印完整堆栈到日志
2. 返回 `codes.Internal` 和 panic 消息给客户端

在 User、Chat、Group 三个服务的 `main.go` 中应用：

```go
s := grpc.NewServer(
    grpc.UnaryInterceptor(grpcrecovery.UnaryServerInterceptor()),
)
```

### 效果

加上 recovery 后，如果 handler panic，Gateway 会收到类似：
```
rpc error: code = Internal desc = internal panic: <具体错误信息>
```
而不是无意义的 EOF，便于定位真正的根因。

---

## [2026-03-03] User 服务注册接口 panic：JWT 配置未初始化

### 现象

调用注册接口返回 500，User 服务错误日志：

```
[gRPC Recovery] panic in /User.UserService/Register: runtime error: invalid memory address or nil pointer dereference
...
NeauIM/pkg/Jwt.(*JWTMiddleware).GenerateToken
    /home/liyan/codes/neauim/backend/pkg/Jwt/JWT.go:145
NeauIM/internal/user/logic/register_and_login.(*RegisterAndLoginLogic).Register
    /home/liyan/codes/neauim/backend/internal/user/logic/register_and_login/impl_register.go:84
```

### 根因

`pkg/Jwt` 包使用全局 `instance` 变量，需要在服务启动时调用 `Jwt.InitJwtConf()` 注入配置。`InitJwtConf` 仅在 Gateway 服务中调用（用于 HTTP 鉴权），但 User 服务在注册和登录逻辑中也调用了 `Jwt.NewJWTMiddleware().GenerateToken()` 生成 token，而 User 服务未初始化 JWT 配置，导致 `instance.config` 为 `nil`，访问 `instance.config.TokenExpire` 时 panic。

与 [2026-03-02] Group 服务 Redis 未初始化 是同类问题——服务使用了某个 pkg 但遗漏了初始化。

### 修复方式

**`internal/user/conf/conf.go`** — Config 结构体添加 JWT 字段：

```go
type Config struct {
    ...
    Jwt      conf.JwtConfig   `yaml:"jwt"`
    ...
}
```

**`internal/user/conf/config.yaml`** — 添加 JWT 配置（与 Gateway 一致）：

```yaml
jwt:
  secretKey: "rM8jI7hB6mH7tZ1nN5"
  tokenExpire: "1h"
  refreshExpire: "168h"
  tokenHeaderKey: "Authorization"
  refreshTokenKey: "Refresh-Token"
  newAccessTokenKey: "New-Access-Token"
```

**`internal/user/cmd/main.go`** — 导入并初始化：

```go
import jwt "NeauIM/pkg/Jwt"

// 初始化基础设施
mysql.InitMysqlConf(&config.Mysql)
redis.InitRedisConf(&config.Redis)
email.InitEmailConf(&config.Email)
jwt.InitJwtConf(&config.Jwt)  // 新增
```

### 预防建议

这是第二次出现"服务使用了 pkg 但漏了 Init"的问题。新增服务对任何 pkg 的依赖时，检查三处：
1. `conf.go` Config 结构体是否包含对应字段
2. `config.yaml` 是否有对应配置块
3. `cmd/main.go` 是否调用了 `Init*Conf()`
