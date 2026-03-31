package singlechat

import (
	pb "NeauIM/pb/Chat"
	"context"
)

type API interface {
	//SendSingleMessage 发送一对一单聊消息
	SendSingleMessage(ctx context.Context, req *pb.SingleChatReq) (*pb.SingleChatResp, error)
}

func New() API {
	return NewSingleChatLogic()
}
