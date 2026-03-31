package user

import (
	pb "NeauIM/pb/User"
	log "NeauIM/pkg/log"
	"context"
	"strconv"
)

func (c *Client) UploadAvatar(ctx context.Context, token string, file []byte, fileExt string) (string, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[UploadAvatar]客户端获取失败：", err)
		return "", err
	}
	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	//调用RPC方法
	resp, err := client.UploadAvatar(ctx, &pb.UploadAvatarReq{
		Token:   token,
		Avatar:  file,
		FileExt: fileExt,
	})
	if err != nil {
		log.Sugar.Error("[UploadAvatar]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}

func (c *Client) GetAvatar(ctx context.Context, userID string) (string, string, error) {
	// 获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[GetAvatar]客户端获取失败：", err)
		return "", "", err
	}
	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	userId, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		log.Sugar.Error("[GetAvatar]UserID从string类型转化为uint64类型失败：", err)
		return "", "", err
	}
	//调用RPC方法
	resp, err := client.GetUserAvatar(ctx, &pb.GetUserAvatarReq{
		UserId: userId,
	})
	if err != nil {
		log.Sugar.Error("[GetAvatar]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", "", err
	}
	return resp.Message, resp.Avatarurl, nil
}
