package avatar

import (
	"NeauIM/internal/user/repo/userinfo"
	pb "NeauIM/pb/User"
	"NeauIM/pb/common"
	Jwt "NeauIM/pkg/Jwt"
	"context"
	"fmt"
	"strconv"

	"strings"
)

type AvatarLogic struct {
	userInfoRepo userinfo.API
}

func NewAvatarLogic() *AvatarLogic {
	return &AvatarLogic{
		userInfoRepo: userinfo.NewAPI(),
	}
}

// UploadAvatar 上传头像
func (a *AvatarLogic) UploadAvatar(ctx context.Context, req *pb.UploadAvatarReq) (*pb.UploadAvatarResp, error) {
	resp := &pb.UploadAvatarResp{
		Status:  common.StatusCode_STATUS_VERIFY_CODE_ERROR,
		Message: "头像上传失败",
	}
	//解析token
	Claims, _, err := Jwt.NewJWTMiddleware().ParseToken(req.Token)
	if err != nil {
		resp.Message = err.Error()
		return resp, nil
	}
	//入参验证
	if len(req.Avatar) == 0 {
		resp.Message = "头像不能为空。"
		return resp, nil
	}
	//设置允许的文件格式
	validExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
	}
	if !validExtensions[strings.ToLower(req.FileExt)] {
		fmt.Println(req.FileExt)
		resp.Message = "不支持的文件格式"
		return resp, nil
	}

	//解析数据
	UserID := Claims.UserID
	//生成文件夹
	filePath := "statics/avatar/" + strconv.FormatUint(UserID, 10)
	//封装信息
	info := &userinfo.UserInfo{
		UserID: UserID,
		Avatar: filePath,
	}

	//存入图片
	err = a.userInfoRepo.SaveAvatar(ctx, info, req.Avatar)
	if err != nil {
		resp.Message = err.Error()
		return resp, nil
	}
	return &pb.UploadAvatarResp{
		Status:  common.StatusCode_STATUS_OK,
		Message: "头像上传成功",
	}, nil
}

// GetUserAvatar 获取头像
func (a *AvatarLogic) GetUserAvatar(ctx context.Context, req *pb.GetUserAvatarReq) (*pb.GetUserAvatarResp, error) {
	resp := &pb.GetUserAvatarResp{
		Status:    common.StatusCode_STATUS_VERIFY_CODE_ERROR,
		Message:   "获取头像失败",
		Avatarurl: "",
	}
	//入参验证
	GetUSerID := req.UserId
	if strconv.FormatUint(GetUSerID, 10) == "" {
		resp.Message = "用户ID不能为空"
		return resp, nil
	}
	avatarUrl, err := a.userInfoRepo.GetAvatar(ctx, strconv.FormatUint(req.UserId, 10))
	if err != nil {
		resp.Message = "获取用户头像失败：" + err.Error()
		return resp, nil
	}
	return &pb.GetUserAvatarResp{
		Status:    common.StatusCode_STATUS_OK,
		Message:   "获取头像成功",
		Avatarurl: avatarUrl,
	}, nil
}
