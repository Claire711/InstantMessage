package mysql

import (
	"database/sql"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"NeauIM/conf"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	safeMysqlConfig atomic.Value // 并发安全的 MySQL 配置
	mysqlClient     *gorm.DB     // MySQL 客户端实例
	once            sync.Once    // 确保初始化只执行一次
)

func InitMysqlConf(mysqlConfig *conf.MysqlConfig) { // 初始化 MySQL 配置，main 函数中调用
	// 存储在并发安全的变量中
	safeMysqlConfig.Store(mysqlConfig)
}

// GetMysqlConfig 获取 MySQL 配置
func GetMysqlConfig() *conf.MysqlConfig {
	return safeMysqlConfig.Load().(*conf.MysqlConfig)
}

// InitMysql 创建一个新的 MySQL 客户端
func InitMysql() error {
	var err error
	once.Do(func() {
		mysqlConfig := GetMysqlConfig()
		// 0.构建dsn
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%t&loc=%s",
			mysqlConfig.Username,
			mysqlConfig.Password,
			mysqlConfig.Host,
			mysqlConfig.Port,
			mysqlConfig.Database,
			mysqlConfig.Charset,
			mysqlConfig.ParseTime,
			mysqlConfig.Loc)
		// 1.连接数据库

		mysqlClient, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			return
		}
		// 2.配置连接池
		var sqlDB *sql.DB
		sqlDB, err = mysqlClient.DB()
		if err != nil {
			return
		}
		sqlDB.SetConnMaxLifetime(time.Duration(mysqlConfig.ConnMaxLifetime)) // 设置连接最大生命周期
		sqlDB.SetConnMaxIdleTime(time.Duration(mysqlConfig.ConnMaxIdleTime)) // 设置连接最大空闲时间

	})
	return err
}

// Instance 获取一个 MySQL 客户端实例
func Instance() *gorm.DB {
	if err := InitMysql(); err != nil {
		return nil
	}
	return mysqlClient
}
