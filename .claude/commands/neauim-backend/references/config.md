# Configuration Management

## 配置架构

每个服务拥有独立的配置文件，通过 `runtime.Caller(0)` 定位 config.yaml 位置。
共享配置类型定义在 `conf/conf.go` 中 (纯类型，无 Init 函数)。

## 各服务配置文件

### Register: `internal/register/conf/config.yaml`
```yaml
grpc:
  addr: "0.0.0.0:9100"
redis:
  addr: "14.103.224.95:6379"
  password: "***"
  db: 0
  pool_size: 10
log:
  env: "prod"
```

### User: `internal/user/conf/config.yaml`
```yaml
service:
  name: "user"
grpc:
  addr: "0.0.0.0:9101"
registry:
  addr: "0.0.0.0:9100"
mysql: { host, port, user, password, dbname, charset, max_idle, max_open, max_life_time }
redis: { addr, password, db, pool_size }
email: { host, port, from, password }
log:
  env: "prod"
```

### Chat: `internal/chat/conf/config.yaml`
```yaml
service:
  name: "chat"
grpc:
  addr: "0.0.0.0:9102"
registry:
  addr: "0.0.0.0:9100"
mongodb: { addr, username, password, database, auth_source, max_pool, min_pool, max_idle_time }
log:
  env: "prod"
```

### Group: `internal/group/conf/config.yaml`
```yaml
service:
  name: "group"
grpc:
  addr: "0.0.0.0:9103"
registry:
  addr: "0.0.0.0:9100"
mysql: { ... }
log:
  env: "prod"
```

### Gateway: `internal/gateway/conf/config.yaml`
```yaml
registry:
  addr: "0.0.0.0:9100"
gin:
  addr: "0.0.0.0:8108"
jwt:
  secret_key: "***"
  access_token_ttl: "1h"
  refresh_token_ttl: "168h"
  skip_paths:
    - "/users/getVerifyCode"
    - "/users/register"
    - "/users/login"
log:
  env: "prod"
```

## 共享类型定义 (`conf/conf.go`)
```go
// 各服务 import 复用这些类型
type MysqlConfig struct { ... }
type RedisConfig struct { ... }
type MongoDBConfig struct { ... }
type EmailConfig struct { ... }
type GRPCConfig struct { ... }
type GinConfig struct { ... }
type LogConfig struct { ... }
type JwtConfig struct { ... }
```

## 配置加载方式
- 各服务 `conf/conf.go` 使用 `runtime.Caller(0)` 获取当前文件目录
- 拼接 `config.yaml` 路径，通过 `os.ReadFile` + `yaml.v3` 解析
- 返回服务特定的 Config 结构体

## 端口分配
| 服务 | 端口 | 协议 |
|------|------|------|
| Register | 9100 | gRPC |
| User | 9101 | gRPC |
| Chat | 9102 | gRPC |
| Group | 9103 | gRPC |
| Gateway | 8108 | HTTP |

## JWT 配置
- Algorithm: HS256
- Access Token TTL: 1h
- Refresh Token TTL: 168h (7天)
- Skip Paths: /users/getVerifyCode, /users/register, /users/login

## Log 配置
- 日志文件: `./logs/YYYY-MM-DD/`
- 轮转: 10MB/文件, 5 备份, 30天保留, 压缩
