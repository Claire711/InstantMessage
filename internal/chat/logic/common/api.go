package common

import (
	pb "NeauIM/pb/Chat"
	"context"
)

type API interface {
	//GetChatHistory 获取聊天记录
	GetChatHistory(ctx context.Context, req *pb.GetChatHistoryReq) (*pb.GetChatHistoryResp, error)
	//GetGroupChatHistory 获取群聊记录
	GetGroupChatHistory(ctx context.Context, req *pb.GetChatHistoryReq) (*pb.GetChatHistoryResp, error)
	//SaveOfflineMessage 保存离线消息
	SaveOfflineMessage(ctx context.Context, req *pb.SaveOfflineMessageReq) (*pb.SaveOfflineMessageResp, error)
	//GetOfflineMessages 获取离线消息
	GetOfflineMessages(ctx context.Context, req *pb.GetOfflineMessagesReq) (*pb.GetOfflineMessagesResp, error)
}

func New() API {
	return NewCommonLogic()
}
