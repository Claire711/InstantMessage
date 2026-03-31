package message

type Message struct {
	MessageID uint64 `bson:"message_id"`
	FromID    uint64 `bson:"from_id"`
	ToID      uint64 `bson:"to_id"`
	Content   string `bson:"content"`
	Type      int32  `bson:"type"`
	Time      string `bson:"time"`
	IsOffline bool   `bson:"is_offline"` // 标识是否为离线消息
	Status    string `bson:"status"`     // 消息状态: sent(已发送但对方未在线), delivered(已发送), failed(发送失败)
}
