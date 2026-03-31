package userinfo

import (
	log "NeauIM/pkg/log"
	"NeauIM/pkg/mysql"
	"NeauIM/pkg/redis"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"gorm.io/gorm"
)

type userInfoRepo struct {
	client *redis.Client
	db     *gorm.DB
}

func newUserInfoRepo() *userInfoRepo {
	return &userInfoRepo{
		client: redis.Instance(),
		db:     mysql.Instance(),
	}
}

func (u *userInfoRepo) SaveUserInfo(ctx context.Context, userInfo *UserInfo) error {
	data := map[string]interface{}{
		"user_id":   userInfo.UserID,
		"user_name": userInfo.UserName,
		"password":  userInfo.Password,
		"email":     userInfo.Email,
		"sex":       userInfo.Sex,
	}
	if userInfo.Avatar != "" {
		data["avatar"] = userInfo.Avatar
	}
	return u.db.Model(&UserInfo{}).Create(data).Error
}

func (u *userInfoRepo) CheckUserIdExists(ctx context.Context, userID uint64) (bool, error) {
	var count int64
	err := u.db.Model(&UserInfo{}).Where("user_id = ?", userID).Limit(1).Count(&count).Error
	return count > 0, err
}
func (u *userInfoRepo) CheckUserExists(ctx context.Context, userInfo *UserInfo) (bool, error) {
	var result int64
	u.db.Model(&UserInfo{}).
		Where("user_name=? or email=? ", userInfo.UserName, userInfo.Email).Limit(1).
		Count(&result)
	if result <= 0 {
		return false, nil
	}
	return true, nil
}

func (u *userInfoRepo) CheckUserExistsByEmail(ctx context.Context, email string) (bool, uint64, error) {
	var userInfo *UserInfo
	err := u.db.Model(&UserInfo{}).Select("user_id").Where("email=?", email).First(&userInfo).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, 0, errors.New("用户不存在！")
	}
	if err != nil {
		return false, 0, err
	}
	return true, userInfo.UserID, nil
}

func (u *userInfoRepo) VerifyPassword(ctx context.Context, info *UserInfo) (bool, error) {
	var userInfo *UserInfo
	if err := u.db.Model(&UserInfo{}).Select("password").Where("email=?", info.Email).First(&userInfo).Error; err != nil {
		return false, err
	}
	if userInfo.Password == info.Password {
		return true, nil
	}
	return false, nil
}

func (u *userInfoRepo) SaveAvatar(ctx context.Context, info *UserInfo, file []byte) error {
	//创建目录
	err := os.MkdirAll("../"+info.Avatar, 0755)
	if err != nil {
		return err
	}
	//存入项目目录下 static/avatar
	info.Avatar = info.Avatar + "/avatar.jpg"
	err = os.WriteFile("../"+info.Avatar, file, 0644)
	if err != nil {
		return err
	}

	//存入数据库
	err = u.db.Model(&UserInfo{}).Where("user_id=?", info.UserID).Update("avatar", info.Avatar).Error
	if err != nil {
		return err
	}
	//存入redis
	key := "avatar:" + strconv.FormatUint(info.UserID, 10)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	//缓存头像路径
	result := u.client.Rdb.Set(ctx, key, info.Avatar, 1*time.Hour)
	if result.Err() != nil {
		return result.Err()
	}
	return nil
}

func (u *userInfoRepo) GetAvatar(ctx context.Context, userID string) (string, error) {
	var avatarPath string
	var userInfo *UserInfo
	// 先查询Redis缓存
	avatarPath, err := u.client.Rdb.Get(ctx, "avatar:"+userID).Result()
	// 处理Redis查询结果
	if err != nil || avatarPath == "" {
		if avatarPath == "" {
			// Redis中不存在，查询数据库
			err = u.db.Model(&UserInfo{}).Where("user_id=?", userID).Select("avatar").First(&userInfo).Error
			if err != nil {
				log.Sugar.Warn("查询数据库失败：", err)
				return "", fmt.Errorf("查询数据库失败: %s", err.Error())
			}
			// 数据库查询成功，写入Redis缓存
			avatarPath = userInfo.Avatar
			key := "avatar:" + userID
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			//设置过期时间为1h
			result := u.client.Rdb.Set(ctx, key, avatarPath, 1*time.Hour)
			if result.Err() != nil {
				log.Sugar.Warn("存入redis失败：", result.Err())
				return "", result.Err()
			}

			return avatarPath, nil
		}

		// 其他Redis错误
		log.Sugar.Warn("查询Redis失败: ", err)
		return "", fmt.Errorf("查询Redis失败: %w", err)
	}

	// Redis查询成功，直接返回结果
	return avatarPath, nil
}

func (u *userInfoRepo) GetUserInfoByEmail(ctx context.Context, email string) (*UserInfo, error) {
	var userInfo *UserInfo
	if err := u.db.Model(&UserInfo{}).Where("email=?", email).First(&userInfo).Error; err != nil {
		return nil, err
	}
	if info, err := u.getUserFriendIDs(ctx, userInfo); err != nil {
		return nil, err
	} else {
		userInfo.FriendIDs = info.FriendIDs
	}
	return userInfo, nil
}

func (u *userInfoRepo) GetUserInfoByName(ctx context.Context, userName string) (*UserInfo, error) {
	var userInfo *UserInfo
	if err := u.db.Model(&UserInfo{}).Where("user_name=?", userName).First(&userInfo).Error; err != nil {
		return nil, err
	}
	if info, err := u.getUserFriendIDs(ctx, userInfo); err != nil {
		return nil, err
	} else {
		userInfo.FriendIDs = info.FriendIDs
	}
	return userInfo, nil
}

func (u *userInfoRepo) GetUserInfoByID(ctx context.Context, userID uint64) (*UserInfo, error) {
	var userInfo *UserInfo
	if err := u.db.Model(&UserInfo{}).Where("user_id = ?", userID).Find(&userInfo).Error; err != nil {
		return nil, err
	}
	if info, err := u.getUserFriendIDs(ctx, userInfo); err != nil {
		return nil, err
	} else {
		userInfo.FriendIDs = info.FriendIDs
	}
	return userInfo, nil
}

func (u *userInfoRepo) GetUserInfoLists(ctx context.Context, filter *InfoEventFilter) ([]*UserInfo, error) {
	var userInfos []*UserInfo
	if err := u.db.Model(&UserInfo{}).Scopes(filter.gormScope()).Find(&userInfos).Error; err != nil {
		return nil, err
	}
	for _, userInfo := range userInfos {
		if info, err := u.getUserFriendIDs(ctx, userInfo); err != nil {
			return nil, err
		} else {
			userInfo.FriendIDs = info.FriendIDs
		}
	}
	return userInfos, nil
}

func (u *userInfoRepo) getUserFriendIDs(ctx context.Context, userInfo *UserInfo) (*UserInfo, error) {
	_ = ctx
	var friends []*UserFriend
	if err := u.db.Model(&UserFriend{}).Where("user_id = ? or friend_id = ?", userInfo.UserID, userInfo.UserID).
		Where("status = ?", 1). // 只查询已添加的好友
		Find(&friends).Error; err != nil {
		return nil, err
	}
	var friendIDs []uint64
	for _, friend := range friends {
		if friend.UserID == userInfo.UserID {
			friendIDs = append(friendIDs, friend.FriendID)
		} else {
			friendIDs = append(friendIDs, friend.UserID)
		}
	}
	userInfo.FriendIDs = friendIDs
	return userInfo, nil

}

// AddFriendApplication 添加好友申请
func (u *userInfoRepo) AddFriendApplication(ctx context.Context, useremail string, friendemail string) error {
	//存入redis
	key := "friend_application:" + useremail + friendemail
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	//缓存好友申请，设置申请过期时间为3天
	result := u.client.Rdb.Set(ctx, key, "true", 3*24*time.Hour)
	if result.Err() != nil {
		return result.Err()
	}
	return nil
}

// GetFriendApplication 获取好友申请
func (u *userInfoRepo) GetFriendApplication(ctx context.Context, useremail string, friendemail string) (bool, error) {
	key := "friend_application:" + useremail + friendemail
	result, err := u.client.Rdb.Get(ctx, key).Result()
	if err == u.client.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if result == "true" {
		return true, nil
	} else {
		return false, nil
	}
}

// DeleteFriendApplication 删除好友申请
func (u *userInfoRepo) DeleteFriendApplication(ctx context.Context, useremail string, friendemail string) error {
	key := "friend_application:" + useremail + friendemail
	err := u.client.Rdb.Del(ctx, key).Err()
	if err == u.client.Nil {
		return nil
	}
	return err
}

// AddFriend 添加好友
func (u *userInfoRepo) AddFriend(ctx context.Context, userID uint64, friendID uint64) error {
	return u.addUserFriendRelation(ctx, userID, friendID)
}

// addUserFriendRelation 添加双向好友关系
func (u *userInfoRepo) addUserFriendRelation(ctx context.Context, userID, friendID uint64) error {
	_ = ctx
	friend1 := &UserFriend{
		UserID:   userID,
		FriendID: friendID,
		Status:   1,
	}
	if err := u.db.Create(friend1).Error; err != nil {
		return err
	}
	return nil
}
