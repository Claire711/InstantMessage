package service

import (
	commonLogic "NeauIM/internal/chat/logic/common"
	singleChatLogic "NeauIM/internal/chat/logic/singlechat"
	pb "NeauIM/pb/Chat"
	"context"
)

type Service struct {
	pb.UnimplementedChatServiceServer
	singleChatAPI singleChatLogic.API
	commonAPI     commonLogic.API
}

func NewService() *Service {
	return &Service{
		singleChatAPI: singleChatLogic.New(),
		commonAPI:     commonLogic.New(),
	}
}

func (s *Service) SendSingleMessage(ctx context.Context, req *pb.SingleChatReq) (*pb.SingleChatResp, error) {
	return s.singleChatAPI.SendSingleMessage(ctx, req)
}

func (s *Service) GetChatHistory(ctx context.Context, req *pb.GetChatHistoryReq) (*pb.GetChatHistoryResp, error) {
	return s.commonAPI.GetChatHistory(ctx, req)
}

// SaveOfflineMessage 保存离线消息
func (s *Service) SaveOfflineMessage(ctx context.Context, req *pb.SaveOfflineMessageReq) (*pb.SaveOfflineMessageResp, error) {
	return s.commonAPI.SaveOfflineMessage(ctx, req)
}

// GetOfflineMessages 获取离线消息
func (s *Service) GetOfflineMessages(ctx context.Context, req *pb.GetOfflineMessagesReq) (*pb.GetOfflineMessagesResp, error) {
	return s.commonAPI.GetOfflineMessages(ctx, req)
}
