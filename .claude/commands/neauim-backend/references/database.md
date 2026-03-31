# Database & Storage

## MySQL (GORM) - 关系数据

### 数据库: `neauim`

#### 表: `user_info` - 用户信息
| 字段 | 类型 | 说明 |
|------|------|------|
| user_id | uint64 (PK) | 用户ID |
| user_name | string | 用户名 |
| password | string | 密码 (加密) |
| email | string (unique) | 邮箱 |
| sex | int | 性别 |
| avatar | string | 头像路径 |
| admin | bool | 是否管理员 |
| created_at | time | 创建时间 |
| updated_at | time | 更新时间 |
| deleted_at | time (soft) | 软删除 |

#### 表: `user_friend` - 好友关系
| 字段 | 类型 | 说明 |
|------|------|------|
| user_id | uint64 | 用户ID |
| friend_id | uint64 | 好友ID |
| status | int | 0:待确认 1:已确认 2:已屏蔽 |
| created_at/updated_at/deleted_at | time | 时间戳 |

#### 表: `group_info` - 群组信息
| 字段 | 类型 | 说明 |
|------|------|------|
| group_id | uint64 (PK) | 群组ID |
| group_name | string | 群名 |
| owner_id | uint64 | 群主ID |
| avatar | string | 群头像 |
| notice | string | 群公告 |
| created_at/updated_at/deleted_at | time | 时间戳 |

#### 表: `group_member` - 群组成员
| 字段 | 类型 | 说明 |
|------|------|------|
| group_id | uint64 | 群组ID |
| user_id | uint64 | 用户ID |
| role | int | 0:成员 1:管理员 2:群主 |
| mute | bool | 是否禁言 |
| created_at/updated_at/deleted_at | time | 时间戳 |

---

## MongoDB - 消息存储

### 数据库: `neauim`

#### 集合: `message` - 聊天消息
| 字段 | 类型 | 说明 |
|------|------|------|
| message_id | int64 | Snowflake ID |
| from_id | uint64 | 发送者ID |
| to_id | uint64 | 接收者ID |
| content | string | 消息内容 |
| type | int | 消息类型 |
| time | int64 | 发送时间 |
| is_offline | bool | 是否离线消息 |
| status | string | sent/delivered/failed |

---

## Redis - 缓存层 + 服务注册

### 服务注册 Key (注册中心使用)
| Key Pattern | TTL | 用途 |
|-------------|-----|------|
| `service:{name}` | 15s | 服务地址注册 (心跳 10s 续期) |

### 业务缓存 Key
| Key Pattern | TTL | 用途 |
|-------------|-----|------|
| `avatar:{user_id}` | 1h | 用户头像 URL 缓存 |
| `friend_application:{email1}{email2}` | 3d | 好友申请状态追踪 |
| (验证码相关 key) | 3d | 邮箱验证码存储 |

### 用途
- **服务注册中心**: 存储服务地址 + TTL 过期自动摘除
- 头像缓存 (减少 MySQL 查询)
- 验证码存储和过期
- 好友申请去重和防刷
- 分布式锁 (频率限制)

---

## ID 生成
- **Snowflake 算法** (`pkg/utils/snowflake.go`)
- 用于生成 message_id 等分布式唯一 ID
