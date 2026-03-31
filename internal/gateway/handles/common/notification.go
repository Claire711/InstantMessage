package chat

import (
	"NeauIM/internal/gateway/handles/chat"
	log "NeauIM/pkg/log"
	"fmt"
)

type Notification struct{}

func NewNotification() *Notification {
	return &Notification{}
}

// SendFriendNotification 发送好友相关通知	messageType: 1:添加好友  2:同意添加好友  3:拒绝添加好友
func (n *Notification) SendFriendNotification(from_Id uint64, to_Id uint64, messageType int32) error {
	chatManager := chat.GetWebSocketManager()
	if messageType == 1 {
		err := chatManager.SendMessageToUser(&chat.Message{
			FromId:      from_Id,
			ToId:        to_Id,
			Content: 	 fmt.Sprintf("系统通知: 用户 %d 请求添加你为好友", from_Id),
			Type:    0,
		}, 1)
		if err != nil {
			log.Sugar.Error("[发送好友通知失败]:", err)
			return err
		}
	} else if messageType == 2 {
		err := chatManager.SendMessageToUser(&chat.Message{
			FromId:      from_Id,
			ToId:        to_Id,
			Content: 	 fmt.Sprintf("系统通知: 用户 %d 同意添加你为好友", from_Id),
			Type:    0,
		}, 1)
		if err != nil {
			log.Sugar.Error("[发送好友通知失败]:", err)
			return err
		}
	} else if messageType == 3 {
		err := chatManager.SendMessageToUser(&chat.Message{
			FromId:      from_Id,
			ToId:        to_Id,
			Content: 	 fmt.Sprintf("系统通知: 用户 %d 拒绝添加你为好友", from_Id),
			Type:    0,
		}, 1)
		if err != nil {
			log.Sugar.Error("[发送好友通知失败]:", err)
			return err
		}
	}
	return nil
}

// SendGroupNotification 发送群相关通知
func (n *Notification) SendGroupNotification(from_Id uint64, to_Id uint64, groupID uint64, messageType int32) error {
	chatManager := chat.GetWebSocketManager()
	if messageType == 1 {
		err := chatManager.SendMessageToUser(&chat.Message{
			FromId:      from_Id,
			ToId:        to_Id,
			Content: 	 fmt.Sprintf("系统通知: 用户 %d 请求加入群 %d", from_Id, groupID),
			Type:    0,
		}, 1)
		if err != nil {
			log.Sugar.Error("[发送群通知失败]:", err)
			return err
		}
	} else if messageType == 2 {
		err := chatManager.SendMessageToUser(&chat.Message{
			FromId:      from_Id,
			ToId:        to_Id,
			Content: 	 fmt.Sprintf("系统通知: 已同意您加入群 %d", groupID),
			Type:    0,
		}, 1)
		if err != nil {
			log.Sugar.Error("[发送群通知失败]:", err)
			return err
		}
	} else if messageType == 3 {	
		err := chatManager.SendMessageToUser(&chat.Message{
			FromId:      from_Id,
			ToId:        to_Id,
			Content: 	 fmt.Sprintf("系统通知: 已拒绝您加入群 %d", groupID),
			Type:    0,
		}, 1)
		if err != nil {
			log.Sugar.Error("[发送群通知失败]:", err)
			return err
		}
	} else if messageType == 4 {
		err := chatManager.SendMessageToUser(&chat.Message{
			FromId:      from_Id,
			ToId:        to_Id,
			Content: 	 fmt.Sprintf("系统通知: 用户 %d 邀请你加入群 %d", from_Id, groupID),
			Type:    0,
		}, 1)
		if err != nil {
			log.Sugar.Error("[发送群通知失败]:", err)
			return err
		}
	} else if messageType == 5 {
		err := chatManager.SendMessageToUser(&chat.Message{
			FromId:      from_Id,
			ToId:        to_Id,
			Content: 	 fmt.Sprintf("系统通知: 用户 %d 已同意加入群 %d", from_Id, groupID),
			Type:    0,
		}, 1)
		if err != nil {
			log.Sugar.Error("[发送群通知失败]:", err)
			return err
		}
	} else if messageType == 6 {
		err := chatManager.SendMessageToUser(&chat.Message{
			FromId:      from_Id,
			ToId:        to_Id,
			Content: 	 fmt.Sprintf("系统通知: 用户 %d 已拒绝加入群 %d", from_Id, groupID),
			Type:    0,
		}, 1)
		if err != nil {
			log.Sugar.Error("[发送群通知失败]:", err)
			return err
		}
	}
	return nil
}