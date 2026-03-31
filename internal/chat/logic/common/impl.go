package common

import (
	"NeauIM/internal/chat/repo/message"
	pb "NeauIM/pb/Chat"
	"NeauIM/pb/common"
	"NeauIM/pkg/utils"
	"context"
	"time"
)

type CommonLogic struct {
	messageRepo message.API
}

func NewCommonLogic() *CommonLogic {
	return &CommonLogic{
		messageRepo: message.NewAPI(),
	}
}

// GetChatHistory 获取聊天记录
func (c *CommonLogic) GetChatHistory(ctx context.Context, req *pb.GetChatHistoryReq) (*pb.GetChatHistoryResp, error) {
	resp := &pb.GetChatHistoryResp{
		Status:  common.StatusCode_STATIUS_CHAT_ERROR,
		Message: "获取聊天记录失败",
	}

	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	messages, totalCount, err := c.messageRepo.GetChatHistory(ctx, req.UserId, req.TargetId, req.Page, req.PageSize, req.StartTime, req.EndTime)
	if err != nil {
		resp.Message = "查询聊天记录失败: " + err.Error()
		return resp, err
	}

	var protoMessages []*pb.MessageInfo
	for _, msg := range messages {
		protoMsg := &pb.MessageInfo{
			MessageId:   msg.MessageID,
			MessageInfo: msg.Content,
			MessageType: msg.Type,
			MessageTime: msg.Time,
			FromId:      msg.FromID,
			ToId:        msg.ToID,
		}
		protoMessages = append(protoMessages, protoMsg)
	}

	// 计算是否还有更多数据
	hasMore := (req.Page * req.PageSize) < totalCount

	return &pb.GetChatHistoryResp{
		Status:      common.StatusCode_STATUS_OK,
		Message:     "获取聊天记录成功",
		Messages:    protoMessages,
		TotalCount:  totalCount,
		CurrentPage: req.Page,
		PageSize:    req.PageSize,
		HasMore:     hasMore,
	}, nil
}

// GetGroupChatHistory 获取群聊记录 
func (c *CommonLogic) GetGroupChatHistory(ctx context.Context, req *pb.GetChatHistoryReq) (*pb.GetChatHistoryResp, error) {
	resp := &pb.GetChatHistoryResp{
		Status:  common.StatusCode_STATIUS_CHAT_ERROR,
		Message: "获取群聊记录失败",
	}
	// TODO: 实现群聊记录查询逻辑

	return resp, nil
}

// SaveOfflineMessage 保存离线消息
func (c *CommonLogic) SaveOfflineMessage(ctx context.Context, req *pb.SaveOfflineMessageReq) (*pb.SaveOfflineMessageResp, error) {
	resp := &pb.SaveOfflineMessageResp{
		Status:  common.StatusCode_STATIUS_CHAT_ERROR,
		Message: "保存离线消息失败",
	}

	// 生成唯一消息ID
	req.Message.MessageId = uint64(utils.GenerateSnowflakeID())
	req.Message.MessageTime = time.Now().Format("2006-01-02 15:04:05")

	// 封装消息
	msg := &message.Message{
		MessageID: req.Message.MessageId,
		FromID:    req.Message.FromId,
		ToID:      req.Message.ToId,
		Content:   req.Message.MessageInfo,
		Type:      req.Message.MessageType,
		Time:      req.Message.MessageTime,
		IsOffline: true,   // 标记为离线消息
		Status:    "sent", // 离线消息状态为sent
	}

	// 保存离线消息
	ok, err := c.messageRepo.SaveMessage(ctx, msg)
	if err != nil {
		resp.Message = "保存离线消息失败: " + err.Error()
		return resp, err
	}

	if !ok {
		resp.Message = "保存离线消息失败"
		return resp, nil
	}

	return &pb.SaveOfflineMessageResp{
		Status:  common.StatusCode_STATUS_OK,
		Message: "离线消息保存成功",
	}, nil
}

// GetOfflineMessages 获取离线消息
func (c *CommonLogic) GetOfflineMessages(ctx context.Context, req *pb.GetOfflineMessagesReq) (*pb.GetOfflineMessagesResp, error) {
	resp := &pb.GetOfflineMessagesResp{
		Status:  common.StatusCode_STATIUS_CHAT_ERROR,
		Message: "获取离线消息失败",
	}

	// 获取用户的离线消息
	messages, err := c.messageRepo.GetOfflineMessages(ctx, req.UserId)
	if err != nil {
		resp.Message = "获取离线消息失败: " + err.Error()
		return resp, err
	}

	// 封装消息
	var protoMessages []*pb.MessageInfo
	for _, msg := range messages {
		protoMsg := &pb.MessageInfo{
			MessageId:   msg.MessageID,
			MessageInfo: msg.Content,
			MessageType: msg.Type,
			MessageTime: msg.Time,
			FromId:      msg.FromID,
			ToId:        msg.ToID,
		}
		protoMessages = append(protoMessages, protoMsg)
	}

	return &pb.GetOfflineMessagesResp{
		Status:   common.StatusCode_STATUS_OK,
		Message:  "获取离线消息成功",
		Messages: protoMessages,
	}, nil
}
