package message

import (
	log "NeauIM/pkg/log"
	"NeauIM/pkg/mongodb"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type messageRepo struct {
	mongo *mongo.Client
}

func newMessageRepo() *messageRepo {
	return &messageRepo{
		mongo: mongodb.Instance(),
	}
}

func (m *messageRepo) SaveMessage(ctx context.Context, msg *Message) (bool, error) {
	// 统一使用message集合存储所有消息
	collectionName := "message"

	// 设置默认状态
	if msg.Status == "" {
		if msg.IsOffline {
			msg.Status = "sent" // 离线消息状态为sent
		} else {
			msg.Status = "delivered" // 在线消息状态为delivered
		}
	}

	if msg.IsOffline {
		log.Sugar.Infof("存储离线消息: 消息ID=%d, 接收者=%d", msg.MessageID, msg.ToID)
	} else {
		log.Sugar.Infof("存储普通消息: 消息ID=%d, 接收者=%d", msg.MessageID, msg.ToID)
	}

	result, err := m.mongo.Database("neauim").Collection(collectionName).InsertOne(ctx, msg)
	if err != nil {
		log.Sugar.Error("消息存储失败：", result.InsertedID, err)
		return false, err
	} else {
		return true, nil
	}
}

// GetChatHistory 获取聊天记录
func (m *messageRepo) GetChatHistory(ctx context.Context, userID, targetID uint64, page, pageSize int32, startTime, endTime uint64) ([]*Message, int32, error) {
	collection := m.mongo.Database("neauim").Collection("message")

	// 构建查询条件：查找两个用户之间的聊天记录
	filter := bson.M{
		"$or": []bson.M{
			{
				"from_id": userID,
				"to_id":   targetID,
			},
			{
				"from_id": targetID,
				"to_id":   userID,
			},
		},
	}

	// 如果指定了时间范围，添加时间过滤条件
	if startTime > 0 || endTime > 0 {
		timeFilter := bson.M{}
		if startTime > 0 {
			timeFilter["$gte"] = startTime
		}
		if endTime > 0 {
			timeFilter["$lte"] = endTime
		}
		if len(timeFilter) > 0 {
			filter["message_id"] = timeFilter // 使用message_id作为时间戳的近似值
		}
	}

	// 计算分页参数
	skip := (page - 1) * pageSize
	limit := pageSize

	// 设置排序：按时间倒序（最新的消息在前）
	opts := options.Find().SetSort(bson.D{{Key: "message_id", Value: -1}}).SetSkip(int64(skip)).SetLimit(int64(limit))

	// 执行查询
	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		log.Sugar.Error("查询聊天记录失败：", err)
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	// 解析结果
	var messages []*Message
	if err = cursor.All(ctx, &messages); err != nil {
		log.Sugar.Error("解析聊天记录失败：", err)
		return nil, 0, err
	}

	// 获取总记录数
	totalCount, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		log.Sugar.Error("统计聊天记录总数失败：", err)
		return nil, 0, err
	}

	return messages, int32(totalCount), nil
}

// GetGroupChatHistory 获取群聊记录
func (m *messageRepo) GetGroupChatHistory(ctx context.Context, groupID uint64, page, pageSize int32, startTime, endTime uint64) ([]*Message, int32, error) {
	// TODO: 实现群聊记录查询
	log.Sugar.Info("群聊记录查询功能待实现，群组ID:", groupID)
	return []*Message{}, 0, nil
}

// SaveGroupMessage 保存群聊消息
func (m *messageRepo) SaveGroupMessage(ctx context.Context, msg *Message) (bool, error) {
	// TODO: 实现群聊消息保存
	log.Sugar.Info("群聊消息保存功能待实现")
	return true, nil
}

// GetOfflineMessages 获取用户的离线消息
func (m *messageRepo) GetOfflineMessages(ctx context.Context, userID uint64) ([]*Message, error) {
	collection := m.mongo.Database("neauim").Collection("message")

	// 查询该用户的离线消息
	filter := bson.M{
		"to_id":      userID,
		"is_offline": true,
		"status":     "sent", // 只获取状态为sent的离线消息
	}

	// 按时间排序，先发送早的消息
	opts := options.Find().SetSort(bson.D{{Key: "message_id", Value: 1}})

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		log.Sugar.Error("查询离线消息失败：", err)
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []*Message
	if err = cursor.All(ctx, &messages); err != nil {
		log.Sugar.Error("解析离线消息失败：", err)
		return nil, err
	}

	// 更新离线消息状态为delivered，而不是删除
	if len(messages) > 0 {
		updateFilter := bson.M{
			"to_id":      userID,
			"is_offline": true,
			"status":     "sent",
		}
		update := bson.M{"$set": bson.M{"status": "delivered"}}

		_, err = collection.UpdateMany(ctx, updateFilter, update)
		if err != nil {
			log.Sugar.Error("更新离线消息状态失败：", err)
		} else {
			log.Sugar.Infof("成功获取并更新 %d 条离线消息状态，用户ID=%d", len(messages), userID)
		}
	}

	return messages, nil
}
