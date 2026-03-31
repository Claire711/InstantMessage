package singlechat

import (
	"NeauIM/internal/chat/repo/message"
	"NeauIM/pb/Chat"
	"NeauIM/pb/common"
	"NeauIM/pkg/utils"
	"context"
	"time"
)

type SingleChatLogic struct {
	messageRepo message.API
}

func NewSingleChatLogic() *SingleChatLogic {
	return &SingleChatLogic{
		messageRepo: message.NewAPI(),
	}
}

// SendSingleMessage 发送一对一单聊消息
func (s *SingleChatLogic) SendSingleMessage(ctx context.Context, req *Chat.SingleChatReq) (*Chat.SingleChatResp, error) {
	resp := &Chat.SingleChatResp{
		Status:  common.StatusCode_STATIUS_CHAT_ERROR,
		Message: "发送失败",
	}

	// 生成唯一消息ID
	req.Message.MessageId = uint64(utils.GenerateSnowflakeID())
	req.Message.MessageTime = time.Now().Format("2006-01-02 15:04:05")
	//封装消息
	msg := &message.Message{
		MessageID: req.Message.MessageId,
		FromID:    req.Message.FromId,
		ToID:      req.Message.ToId,
		Content:   req.Message.MessageInfo,
		Type:      req.Message.MessageType,
		Time:      req.Message.MessageTime,
		IsOffline: false,
		Status:    "delivered",
	}

	// 存储消息到MongoDB
	ok, err := s.messageRepo.SaveMessage(ctx, msg)
	if !ok {
		resp.Message = "消息存储失败"
		return resp, err
	}

	return &Chat.SingleChatResp{
		Status:  common.StatusCode_STATUS_OK,
		Message: "消息发送成功",
	}, nil
}
