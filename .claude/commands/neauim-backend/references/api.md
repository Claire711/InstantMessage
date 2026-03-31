# API Endpoints & Protobuf

## HTTP 路由 (Gateway - Gin)

路由在 `internal/gateway/routes/common/routemanager.go` 中显式注册。

### 公开接口 (通过 JWT skipPaths 跳过认证)
| Method | Path | Handler | 说明 |
|--------|------|---------|------|
| GET | `/users/getVerifyCode` | User.GetVerifyCode | 发送邮箱验证码 |
| POST | `/users/register` | User.Register | 用户注册 |
| POST | `/users/login` | User.Login | 用户登录 |

### 需认证接口 (JWT)

#### User 模块 (`/users/`)
| Method | Path | Handler | 说明 |
|--------|------|---------|------|
| POST | `/users/uploadavatar` | User.UploadAvatar | 上传头像 |
| POST | `/users/getavatar` | User.GetAvatar | 获取用户头像 |
| POST | `/users/send_add_friend_application` | User.SendAddFriendApplication | 发送好友申请 |
| POST | `/users/handle_friend_application` | User.HandleFriendApplication | 处理好友申请 |
| POST | `/users/get_friend_list` | User.GetFriendList | 获取好友列表 |

#### Group 模块 (`/group/`)
| Method | Path | Handler | 说明 |
|--------|------|---------|------|
| POST | `/group/create` | Group.CreateGroup | 创建群组 |
| GET | `/group/info` | Group.GetGroupInfo | 获取群信息 |
| POST | `/group/join` | Group.JoinGroupApplication | 申请加群 |
| POST | `/group/handle_join` | Group.HandleJoinGroupApplication | 处理加群申请 |
| POST | `/group/invite` | Group.InviteUserToGroup | 邀请入群 |
| POST | `/group/handle_invite` | Group.HandleInviteUserToGroup | 处理邀请 |
| POST | `/group/remove` | Group.RemoveUserFromGroup | 移除成员 |

#### Chat 模块 (`/chat/`)
| Method | Path | Handler | 说明 |
|--------|------|---------|------|
| POST | `/chat/sendmessage` | Chat.SendMessage | 发送消息 |
| GET | `/chat/history` | Chat.GetChatHistory | 获取聊天历史 |

#### WebSocket
| Method | Path | Handler | 说明 |
|--------|------|---------|------|
| GET | `/ws/update` | Chat.WsUpdate | WebSocket 连接 |

---

## gRPC / Protobuf 定义

### Register Service (`pb/Register/register.proto`)
```protobuf
service RegisterService {
  rpc Register(RegisterReq) returns (RegisterResp);
  rpc Deregister(DeregisterReq) returns (DeregisterResp);
  rpc Discover(DiscoverReq) returns (DiscoverResp);
  rpc Heartbeat(HeartbeatReq) returns (HeartbeatResp);
}
```

### User Service (`pb/User/user.proto`)
```protobuf
service UserService {
  rpc GetVerifyCode(GetVerifyCodeReq) returns (GetVerifyCodeResp);
  rpc VerifyCode(VerifyCodeReq) returns (VerifyCodeResp);
  rpc GetEmailLockTime(GetVerifyCodeReq) returns (GetEmailLockTimeResp);
  rpc Register(RegisterReq) returns (RegisterResp);
  rpc Login(LoginReq) returns (LoginResp);
  rpc GetUserInfo(GetUserInfoReq) returns (GetUserInfoResp);
  rpc GetFriendList(GetUserInfoReq) returns (GetFriendListResp);
  rpc AddFriendApplication(AddFriendApplicationReq) returns (AddFriendApplicationResp);
  rpc HandleFriendApplication(HandleFriendApplicationReq) returns (HandleFriendApplicationResp);
  rpc CheckIsFriend(CheckIsFriendReq) returns (CheckIsFriendResp);
  rpc UploadAvatar(UploadAvatarReq) returns (UploadAvatarResp);
  rpc GetUserAvatar(GetUserAvatarReq) returns (GetUserAvatarResp);
}
```

### Chat Service (`pb/Chat/chat.proto`)
```protobuf
service ChatService {
  rpc SendSingleMessage(SingleChatReq) returns (SingleChatResp);
  rpc GetChatHistory(GetChatHistoryReq) returns (GetChatHistoryResp);
  rpc SaveOfflineMessage(SaveOfflineMessageReq) returns (SaveOfflineMessageResp);
  rpc GetOfflineMessages(GetOfflineMessagesReq) returns (GetOfflineMessagesResp);
}
```

### Group Service (`pb/Group/group.proto`)
```protobuf
service GroupService {
  rpc CreateGroup(CreateGroupReq) returns (CreateGroupResp);
  rpc GetGroupInfo(GetGroupInfoReq) returns (GetGroupInfoResp);
  rpc JoinGroupApplication(JoinGroupApplicationReq) returns (JoinGroupApplicationResp);
  rpc HandleJoinGroupApplication(HandleJoinGroupApplicationReq) returns (HandleJoinGroupApplicationResp);
  rpc InviteUserToGroup(InviteUserToGroupReq) returns (InviteUserToGroupResp);
  rpc HandleInviteUserToGroup(HandleInviteUserToGroupReq) returns (HandleInviteUserToGroupResp);
  rpc RemoveUserFromGroup(RemoveUserFromGroupReq) returns (RemoveUserFromGroupResp);
}
```

### Common Proto (`pb/common/common.proto`)
```protobuf
enum StatusCode {
  OK = 0;
  ERROR = 1;
  VERIFY_CODE_ERROR = 2;
  USER_ERROR = 3;
  REGISTER_ERROR = 4;
  LOGIN_ERROR = 5;
  FRIEND_ERROR = 6;
  CHAT_ERROR = 7;
  GROUP_ERROR = 8;
}
```

## Protobuf 生成命令
```bash
make proto MODULE=Register
make proto MODULE=User
make proto MODULE=Chat
make proto MODULE=Group
```
注意: Windows 环境下需要 `--plugin` 指定 protoc-gen-go 完整路径。
