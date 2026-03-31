package verifycode

import (
	"NeauIM/internal/user/repo/email"
	pb "NeauIM/pb/User"
	"NeauIM/pb/common"
	"context"
	"crypto/rand"
	"fmt"
	"gopkg.in/gomail.v2"
	"time"
)

type CodeLogic struct {
	verifyRepo email.API
}

// NewVerifyCodeLogic 创建一个新的验证码逻辑处理实例
func NewVerifyCodeLogic() *CodeLogic {
	return &CodeLogic{
		verifyRepo: email.NewEmailRepo(),
	}
}

// GetVerifyCode 生成并发生验证码
func (v *CodeLogic) GetVerifyCode(ctx context.Context, req *pb.GetVerifyCodeReq) (
	*pb.GetVerifyCodeResp, error) {
	errGetVerifyCodeResp := &pb.GetVerifyCodeResp{
		Status:  common.StatusCode_STATUS_VERIFY_CODE_ERROR,
		Message: "获取验证码失败",
	}
	// 0.生成一个随机验证码
	code, err := generateRandomCode()
	if err != nil {
		return errGetVerifyCodeResp, err
	}

	// 1.存储验证码到缓存
	expiration := 5 * time.Minute
	if err := v.verifyRepo.SaveCode(ctx, req.GetEmail(), code, expiration); err != nil {
		return errGetVerifyCodeResp, fmt.Errorf("保存验证码到Redis失败: %w", err)
	}

	// 2.发送验证码到用户邮箱
	if err := v.sendVerifyCode(ctx, req.GetEmail(), code); err != nil {
		return errGetVerifyCodeResp, fmt.Errorf("发送验证码邮件失败: %w", err)
	}

	return &pb.GetVerifyCodeResp{
		Status:  common.StatusCode_STATUS_OK,
		Message: "验证码已发送到您的邮箱",
	}, nil
}

// generateRandomCode 生成一个6位数的随机验证码
func generateRandomCode() (string, error) {
	const code = "1234567890"
	randVerify := make([]byte, 6)
	var result string
	_, err := rand.Read(randVerify)
	if err != nil {
		return "", err
	}
	for i := 0; i < 6; i++ {
		result += string(code[randVerify[i]%byte(len(code))])
	}
	return result, nil
}

// sendVerifyCode 发送验证码到用户邮箱
func (v *CodeLogic) sendVerifyCode(ctx context.Context, email string, code string) error {
	// 0.获取配置信息
	emailConfig := v.verifyRepo.GetEmailConfig(ctx)
	m := gomail.NewMessage()
	m.SetHeader("From", emailConfig.Username)
	m.SetHeader("To", email)
	m.SetHeader("Subject", "NeauIM 验证码")
	htmlBody := fmt.Sprintf(`
    <div style="background-color:#f7f7f7;padding:20px;">
        <div style="max-width:600px;margin:0 auto;background-color:white;border-radius:5px;padding:20px;font-family:Arial,sans-serif;">
            <h2 style="color:#333;">您的验证码</h2>
            <p style="font-size:16px;color:#666;">您好，您的验证码为：</p>
            <div style="margin:20px 0;background-color:#f2f2f2;padding:15px;border-radius:5px;text-align:center;">
                <span style="font-size:24px;font-weight:bold;letter-spacing:5px;color:#3366cc;">%s</span>
            </div>
            <p style="font-size:14px;color:#999;">该验证码5分钟内有效，请勿泄露给他人。</p>
            <p style="font-size:14px;color:#999;">如非本人操作，请忽略此邮件。</p>
        </div>
    </div>
    `, code)
	m.SetBody("text/html", htmlBody)
	d := gomail.NewDialer(emailConfig.Host, emailConfig.Port, emailConfig.Username, emailConfig.Password)
	return d.DialAndSend(m)
}

// GetLockTime 获取锁的时间
func (v *CodeLogic) GetLockTime(ctx context.Context, req *pb.GetVerifyCodeReq) (*pb.GetLockTImeResp, error) {
	if req.GetEmail() == "" {
		return &pb.GetLockTImeResp{
			Status:  common.StatusCode_STATUS_USER_ERROR,
			Message: "邮箱不能为空",
		}, nil
	}
	lockTime, err := v.verifyRepo.GetLockTime(ctx, req.GetEmail())
	if err != nil {
		return &pb.GetLockTImeResp{
			Status:  common.StatusCode_STATUS_VERIFY_CODE_ERROR,
			Message: "获取锁时间失败",
		}, err
	}
	return &pb.GetLockTImeResp{
		Status:   common.StatusCode_STATUS_OK,
		Message:  "获取锁时间成功",
		LockTime: lockTime,
	}, nil
}
