package user

import (
	pb "NeauIM/pb/User"
	log "NeauIM/pkg/log"
	"context"
)

// GetVerifyCode 调用User服务的获取验证码方法
func (c *Client) GetVerifyCode(ctx context.Context, email string) (string, error) {
	// 获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[GetVerifyCode]客户端获取失败：", err)
		return "", err
	}

	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	// 调用RPC方法
	resp, err := client.GetVerifyCode(ctx, &pb.GetVerifyCodeReq{Email: email})
	if err != nil {
		log.Sugar.Error("[GetVerifyCode]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", err
	}

	return resp.Message, nil
}
