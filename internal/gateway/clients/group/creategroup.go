package group

import (
	pb "NeauIM/pb/Group"
	log "NeauIM/pkg/log"
	"context"
)

// CreateGroup 创建群
func (c *Client) CreateGroup(ctx context.Context, ownerID uint64, groupName string) (string, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[CreateGroup]客户端获取失败：", err)
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := client.CreateGroup(ctx, &pb.CreateGroupReq{
		OwnerId: ownerID,
		GroupName: groupName,
	})
	if err != nil {
		log.Sugar.Error("[CreateGroup]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return "", err
	}
	return resp.Message, nil
}

// GetGroupInfo 获取群信息
func (c *Client) GetGroupInfo(ctx context.Context, groupID uint64) (*pb.GetGroupInfoResp, error) {
	//获取gRPC客户端
	client, err := c.getServiceClient()
	if err != nil {
		log.Sugar.Error("[GetGroupInfo]客户端获取失败：", err)
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	resp, err := client.GetGroupInfo(ctx, &pb.GetGroupInfoReq{
		GroupId: groupID,
	})
	if err != nil {
		log.Sugar.Error("[GetGroupInfo]调用RPC方法失败：", err)
		c.ResetOnConnError()
		return nil, err
	}
	return resp, nil
}