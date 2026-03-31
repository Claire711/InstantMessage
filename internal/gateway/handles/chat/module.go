package chat

type Message struct {
	MessageId uint64 `json:"message_id"`
	FromId    uint64 `json:"from_id"`
	ToId      uint64 `json:"to_id"`
	Content   string `json:"content"`
	Type      int32  `json:"type"`  	 // 消息类型 0:文本 1:图片 2:视频 3:语音
	Time      string `json:"time"`
	IsOffline bool   `json:"is_offline"` // 标识是否为离线消息
	Status    string `json:"status"`     // 消息状态: sent(已发送但对方未在线), delivered(已发送), failed(发送失败)
}
