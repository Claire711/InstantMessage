package group

import (
	pb "NeauIM/pb/Group"
	log "NeauIM/pkg/log"
	"context"
)

// JoinGroupApplication 加入群申请
func (c *Client) JoinGroupApplication(ctx context.Context, userID uint64, groupID uint64) (string, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[JoinGroupApplication]客户端获取失败：", err)
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := client.JoinGroupApplication(ctx, &pb.JoinGroupApplicationReq{
		UserId: userID,
		GroupId: groupID,
	})
	if err != nil {
		log.Sugar.Error("[JoinGroupApplication]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}

// HandleJoinGroupApplication 处理加入群申请
func (c *Client) HandleJoinGroupApplication(ctx context.Context, userID uint64, groupID uint64, result uint64) (string, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[HandleJoinGroupApplication]客户端获取失败：", err)
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := client.HandleJoinGroupApplication(ctx, &pb.HandleJoinGroupApplicationReq{
		GroupId: groupID,
		ToId: userID,
		Result: result,
	})
	if err != nil {
		log.Sugar.Error("[HandleJoinGroupApplication]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}

// InviteUserToGroup 邀请用户加入群	
func (c *Client) InviteUserToGroup(ctx context.Context, fromID uint64, toID uint64, groupID uint64) (string, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[InviteUserToGroup]客户端获取失败：", err)
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := client.InviteUserToGroup(ctx, &pb.InviteUserToGroupReq{
		FromId: fromID,
		ToId: toID,
		GroupId: groupID,
	})
	if err != nil {
		log.Sugar.Error("[InviteUserToGroup]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}

// HandleInviteUserToGroup 处理群邀请
func (c *Client) HandleInviteUserToGroup(ctx context.Context, userID uint64, groupID uint64, result uint64) (string, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[HandleInviteUserToGroup]客户端获取失败：", err)
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := client.HandleInviteUserToGroup(ctx, &pb.HandleInviteUserToGroupReq{
		GroupId: groupID,
		ToId: userID,
		Result: result,
	})
	if err != nil {
		log.Sugar.Error("[HandleInviteUserToGroup]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}

// RemoveUserFromGroup 移除群成员
func (c *Client) RemoveUserFromGroup(ctx context.Context, fromID uint64, toID uint64, groupID uint64) (string, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[RemoveUserFromGroup]客户端获取失败：", err)
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := client.RemoveUserFromGroup(ctx, &pb.RemoveUserFromGroupReq{
		FromId: fromID,
		ToId: toID,
		GroupId: groupID,
	})
	if err != nil {
		log.Sugar.Error("[RemoveUserFromGroup]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}
