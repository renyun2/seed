package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/example/gin-boilerplate/config"
	"github.com/example/gin-boilerplate/internal/model"
	"github.com/example/gin-boilerplate/pkg/auth"
	"github.com/example/gin-boilerplate/pkg/database"
	"github.com/example/gin-boilerplate/pkg/kafka"
	"github.com/example/gin-boilerplate/pkg/logger"
	pkgredis "github.com/example/gin-boilerplate/pkg/redis"
	"github.com/example/gin-boilerplate/router"
)

func main() {
	cfgPath := flag.String("config", "config/config.yaml", "配置文件路径")
	flag.Parse()

	// ── 加载配置 ─────────────────────────────────────────────────────────
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// ── 初始化日志 ────────────────────────────────────────────────────────
	if _, err := logger.Init(&cfg.Log); err != nil {
		fmt.Fprintf(os.Stderr, "初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync() //nolint:errcheck

	log := logger.Get()
	log.Info("服务启动",
		zap.String("应用名", cfg.App.Name),
		zap.String("环境", cfg.App.Env),
		zap.Int("端口", cfg.App.Port),
	)

	// ── 初始化 MySQL ──────────────────────────────────────────────────────
	db, err := database.InitMySQL(&cfg.MySQL)
	if err != nil {
		log.Fatal("初始化 MySQL 失败", zap.Error(err))
	}
	defer func() {
		if err := database.CloseMySQL(); err != nil {
			log.Warn("关闭 MySQL 失败", zap.Error(err))
		}
	}()

	// 自动建表（仅新增字段，不删除旧字段，生产环境建议改用 migrate 工具）
	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatal("数据库自动迁移失败", zap.Error(err))
	}

	// 种入初始管理员账户（已存在则跳过）
	seedAdmin(db, log)

	// ── 初始化 Doris（非强依赖，不可用时仅警告）──────────────────────────
	dorisClient, err := database.InitDoris(&cfg.Doris)
	if err != nil {
		log.Warn("初始化 Doris 失败（已跳过）", zap.Error(err))
	} else {
		defer func() {
			if err := dorisClient.Close(); err != nil {
				log.Warn("关闭 Doris 失败", zap.Error(err))
			}
		}()
	}

	// ── 初始化 Redis ──────────────────────────────────────────────────────
	redisClient, err := pkgredis.Init(&cfg.Redis)
	if err != nil {
		log.Fatal("初始化 Redis 失败", zap.Error(err))
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Warn("关闭 Redis 失败", zap.Error(err))
		}
	}()

	// ── 初始化 Kafka 生产者 ───────────────────────────────────────────────
	producer := kafka.NewProducer(&cfg.Kafka)
	defer func() {
		if err := producer.Close(); err != nil {
			log.Warn("关闭 Kafka 生产者失败", zap.Error(err))
		}
	}()

	// ── 初始化 Kafka 消费者 ───────────────────────────────────────────────
	consumer := kafka.NewConsumer(&cfg.Kafka)
	defer consumer.Close()

	// 创建可取消的后台 Context，用于控制消费者 goroutine 的生命周期
	bgCtx, bgCancel := context.WithCancel(context.Background())
	defer bgCancel()

	// 在此注册 Kafka 消息处理器，示例：
	//
	//   if len(cfg.Kafka.Consumer.Topics) > 0 {
	//       _ = consumer.Subscribe(bgCtx, cfg.Kafka.Consumer.Topics[0],
	//           func(ctx context.Context, msg kafkago.Message) error {
	//               log.Info("收到消息",
	//                   zap.String("topic", msg.Topic),
	//                   zap.String("内容", string(msg.Value)),
	//               )
	//               return nil
	//           })
	//   }
	_ = consumer
	_ = producer
	_ = bgCtx

	// ── 启动 HTTP 服务 ────────────────────────────────────────────────────
	r := router.Setup(pkgredis.GetRDB(), cfg)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("HTTP 服务监听中", zap.String("地址", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("HTTP 服务异常", zap.Error(err))
		}
	}()

	// ── 优雅关机 ──────────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("收到关机信号，开始优雅退出…")
	bgCancel() // 停止所有后台 goroutine

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("HTTP 服务强制关闭", zap.Error(err))
	}

	log.Info("服务已干净退出")
}

// seedAdmin 在数据库中创建初始管理员账户。
// 若 admin 账号已存在则静默跳过，保证幂等。
func seedAdmin(db *gorm.DB, log *zap.Logger) {
	var count int64
	db.Model(&model.User{}).Where("username = ?", "admin").Count(&count)
	if count > 0 {
		log.Info("管理员账户已存在，跳过初始化")
		return
	}

	hashed, err := auth.HashPassword("admin123456")
	if err != nil {
		log.Fatal("生成管理员初始密码失败", zap.Error(err))
	}

	admin := &model.User{
		Username: "admin",
		Name:     "超级管理员",
		Email:    "admin@admin.com",
		Password: hashed,
		Role:     model.RoleAdmin,
		Status:   1,
	}

	if err := db.Create(admin).Error; err != nil {
		log.Fatal("创建管理员账户失败", zap.Error(err))
	}

	log.Info("初始管理员账户创建成功",
		zap.String("用户名", "admin"),
		zap.String("邮箱", "admin@admin.com"),
		zap.String("初始密码", "admin123456（请登录后立即修改）"),
	)
}
