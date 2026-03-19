package database

import (
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/example/gin-boilerplate/config"
	"github.com/example/gin-boilerplate/pkg/logger"
)

var mysqlDB *gorm.DB

// InitMySQL 打开 GORM MySQL 连接，配置连接池参数，并通过 Ping 验证连通性。
func InitMySQL(cfg *config.DBConfig) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		// Warn 级别只打印慢查询，避免生产日志过多；调试时可改为 Info
		Logger:                                   gormlogger.Default.LogMode(gormlogger.Warn),
		DisableForeignKeyConstraintWhenMigrating: true,
	}

	db, err := gorm.Open(mysql.Open(cfg.DSN), gormCfg)
	if err != nil {
		return nil, fmt.Errorf("打开 MySQL 连接失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取 sql.DB 失败: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("MySQL Ping 失败: %w", err)
	}

	logger.Info("MySQL 连接成功",
		zap.Int("最大连接数", cfg.MaxOpenConns),
		zap.Int("最大空闲连接", cfg.MaxIdleConns),
	)
	mysqlDB = db
	return db, nil
}

// GetMySQL 返回全局 GORM MySQL 实例。
func GetMySQL() *gorm.DB {
	return mysqlDB
}

// CloseMySQL 关闭底层连接池，进程退出前调用。
func CloseMySQL() error {
	if mysqlDB == nil {
		return nil
	}
	sqlDB, err := mysqlDB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
