package register_and_login

import (
	"NeauIM/internal/user/repo/userinfo"
	pb "NeauIM/pb/User"
	"NeauIM/pb/common"
	"NeauIM/pkg/Jwt"
	ut "NeauIM/pkg/utils"
	"context"
	"errors"
	"strconv"
)

func (r *RegisterAndLoginLogic) Register(ctx context.Context, req *pb.RegisterReq) (*pb.RegisterResp, error) {
	result := &pb.RegisterResp{
		Status:       common.StatusCode_STATUS_REGISTER_ERROR,
		Message:      "注册失败",
		Token:        "",
		RefreshToken: "",
	}
	// 0.参数校验
	if req.UserInfo.UserName == "" || req.UserInfo.Password == "" || req.UserInfo.Email == "" {
		result.Message = "用户名、密码、邮箱不能为空"
		return result, errors.New("用户名、密码、邮箱不能为空")
	}

	// 1.检查验证码是否正确
	if req.Code == "" {
		result.Message = "验证码不能为空"
		return result, errors.New("验证码不能为空")
	}
	ok, err := r.emailRepo.VerifyCode(ctx, req.UserInfo.Email, req.Code)
	if err != nil {
		result.Message = err.Error()
		return result, errors.New("验证码错误")
	}
	if !ok {
		result.Message = "验证码错误"
		return result, nil
	}
	//生成随机12位数的id
	ok = true
	var userID uint64
	for {
		userID, err = strconv.ParseUint(ut.GenerateRandomDigits(12), 10, 64)
		if err != nil {
			result.Message = err.Error()
			continue
		}
		ok, err = r.userInfoRepo.CheckUserIdExists(ctx, userID)
		if err != nil {
			result.Message = err.Error()
		}
		if !ok {
			break
		}
	}

	// 2.封装UseInfo
	userInfo := &userinfo.UserInfo{
		UserName: req.UserInfo.UserName,
		Password: req.UserInfo.Password,
		Email:    req.UserInfo.Email,
		Sex:      req.UserInfo.Sex,
		UserID:   userID,
	}
	// 3.检查用户是否已存在
	flag, err := r.userInfoRepo.CheckUserExists(ctx, userInfo)
	if err != nil {
		result.Message = err.Error()
		return result, errors.New("用户已存在")
	}
	if flag {
		result.Message = "用户已存在"
		return result, errors.New("用户已存在")
	}

	// 4.注册用户
	if err := r.userCommonAPI.SaveUserInfo(ctx, userInfo); err != nil {
		result.Message = err.Error()
		return result, errors.New("注册失败")
	}
	// 5.生成token
	token, refreshToken, err := Jwt.NewJWTMiddleware().GenerateToken(userID, req.UserInfo.Email)
	if err != nil {
		result.Message = err.Error()
		return result, errors.New("生成token失败")
	}

	return &pb.RegisterResp{
		Status:       common.StatusCode_STATUS_OK,
		Message:      "注册成功",
		Token:        token,
		RefreshToken: refreshToken,
	}, nil
}
