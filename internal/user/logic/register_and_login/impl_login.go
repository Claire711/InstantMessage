package register_and_login

import (
	"NeauIM/internal/user/repo/userinfo"
	pb "NeauIM/pb/User"
	"NeauIM/pb/common"
	Jwt "NeauIM/pkg/Jwt"
	"context"
)

func (r *RegisterAndLoginLogic) Login(ctx context.Context, req *pb.LoginReq) (*pb.LoginResp, error) {
	resp := &pb.LoginResp{
		Status:       common.StatusCode_STATUS_LOGIN_ERROR,
		Message:      "登录失败",
		Token:        "",
		RefreshToken: "",
	}
	// 0. 验证参数
	if req.GetEmail() == "" || req.GetPassword() == "" {
		resp.Message = "邮箱和密码不能为空"
		return resp, nil
	}
	// 1. 检查用户是否存在 如果存在则获得userid
	exists, userID, err := r.userInfoRepo.CheckUserExistsByEmail(ctx, req.Email)
	if err != nil {
		resp.Message = err.Error()
		return resp, nil
	}
	if !exists {
		resp.Message = "用户未注册或已注销"
		return resp, nil
	}
	// 2. 验证密码
	info := userinfo.UserInfo{
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
	}
	flag, err := r.userInfoRepo.VerifyPassword(ctx, &info)
	if err != nil {
		resp.Message = err.Error()
		return resp, nil
	}
	if !flag {
		resp.Message = "密码错误"
		return resp, nil
	}
	// 3. 生成Token
	token, refreshtoken, err := Jwt.NewJWTMiddleware().GenerateToken(userID, req.Email)
	if err != nil {
		resp.Message = err.Error()
		return resp, nil
	}
	return &pb.LoginResp{
		Status:       common.StatusCode_STATUS_OK,
		Message:      "登录成功",
		Token:        token,
		RefreshToken: refreshtoken,
	}, nil
}
