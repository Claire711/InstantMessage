package register_and_login

import (
	"NeauIM/internal/user/logic/common"
	"NeauIM/internal/user/repo/email"
	"NeauIM/internal/user/repo/userinfo"
)

type RegisterAndLoginLogic struct {
	emailRepo     email.API
	userInfoRepo  userinfo.API
	userCommonAPI common.API
}

func NewRegisterAndLoginLogic() *RegisterAndLoginLogic {
	return &RegisterAndLoginLogic{
		emailRepo:     email.NewEmailRepo(),
		userInfoRepo:  userinfo.NewAPI(),
		userCommonAPI: common.New(),
	}
}
