package common

import (
	"NeauIM/internal/user/repo/userinfo"
	"context"
)

type impl struct {
	userInfoRepo userinfo.API
}

func New() *impl {
	return &impl{
		userInfoRepo: userinfo.NewAPI(),
	}
}

func (i *impl) SaveUserInfo(ctx context.Context, userInfo *userinfo.UserInfo) error {
	return i.userInfoRepo.SaveUserInfo(ctx, userInfo)
}

func (i *impl) CheckUserExists(ctx context.Context, userInfo *userinfo.UserInfo) (bool, error) {
	return i.userInfoRepo.CheckUserExists(ctx, userInfo)
}

func (i *impl) CheckUserExistsByEmail(ctx context.Context, email string) (bool, uint64, error) {
	return i.userInfoRepo.CheckUserExistsByEmail(ctx, email)
}
