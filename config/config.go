package config

import (
	"fmt"
	"strings"
	"sync"

	"github.com/spf13/viper"
)

var (
	globalConfig *Config
	once         sync.Once
)

// Config 汇聚所有子系统的配置。
type Config struct {
	App   AppConfig   `mapstructure:"app"`
	Log   LogConfig   `mapstructure:"log"`
	JWT   JWTConfig   `mapstructure:"jwt"`
	MySQL DBConfig    `mapstructure:"mysql"`
	Doris DorisConfig `mapstructure:"doris"`
	Redis RedisConfig `mapstructure:"redis"`
	Kafka KafkaConfig `mapstructure:"kafka"`
}

// AppConfig 应用基础配置。
type AppConfig struct {
	Name string `mapstructure:"name"`
	Env  string `mapstructure:"env"`  // development | staging | production
	Port int    `mapstructure:"port"`
}

// IsProd 判断当前是否为生产环境。
func (a *AppConfig) IsProd() bool {
	return a.Env == "production"
}

// IsDev 判断当前是否为开发环境。
func (a *AppConfig) IsDev() bool {
	return a.Env == "development"
}

// LogConfig 日志配置。
type LogConfig struct {
	Level  string        `mapstructure:"level"`  // debug | info | warn | error
	Format string        `mapstructure:"format"` // json | console
	Output string        `mapstructure:"output"` // stdout | file | both
	File   LogFileConfig `mapstructure:"file"`
}

// LogFileConfig 日志文件轮转配置（基于 lumberjack）。
type LogFileConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	Path       string `mapstructure:"path"`
	MaxSize    int    `mapstructure:"max_size"`    // 单文件最大 MB
	MaxBackups int    `mapstructure:"max_backups"` // 最多保留备份数
	MaxAge     int    `mapstructure:"max_age"`     // 最多保留天数
	Compress   bool   `mapstructure:"compress"`    // 是否 gzip 压缩旧文件
}

// JWTConfig JWT 签发与验证配置。
type JWTConfig struct {
	// Secret 签名密钥，生产环境务必替换为随机长字符串并妥善保管
	Secret      string `mapstructure:"secret"`
	// ExpireHours Token 有效时长（小时）
	ExpireHours int    `mapstructure:"expire_hours"`
	// Issuer 签发方标识，写入 JWT iss 字段
	Issuer      string `mapstructure:"issuer"`
}

// DBConfig 通用数据库连接池配置（MySQL 复用）。
type DBConfig struct {
	DSN             string `mapstructure:"dsn"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"` // 单位：秒
}

// DorisConfig Doris 专属配置，在通用连接池基础上增加 HTTP Stream Load 参数。
type DorisConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`      // MySQL 协议端口，默认 9030
	HTTPPort        int    `mapstructure:"http_port"` // HTTP API 端口，默认 8030
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	Database        string `mapstructure:"database"`
	DSN             string `mapstructure:"dsn"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

// RedisConfig Redis 连接配置。
type RedisConfig struct {
	Addr         string `mapstructure:"addr"`
	Password     string `mapstructure:"password"`
	DB           int    `mapstructure:"db"`
	PoolSize     int    `mapstructure:"pool_size"`
	DialTimeout  int    `mapstructure:"dial_timeout"`  // 单位：秒
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
}

// KafkaConfig Kafka 生产者与消费者配置。
type KafkaConfig struct {
	Brokers  []string         `mapstructure:"brokers"`
	Producer KafkaProducerCfg `mapstructure:"producer"`
	Consumer KafkaConsumerCfg `mapstructure:"consumer"`
}

// KafkaProducerCfg 生产者参数。
type KafkaProducerCfg struct {
	Topic        string `mapstructure:"topic"`
	BatchSize    int    `mapstructure:"batch_size"`    // 批量发送条数
	BatchTimeout int    `mapstructure:"batch_timeout"` // 批量等待超时 ms
	RequiredAcks int    `mapstructure:"required_acks"` // 0=不等待 1=Leader -1=全部副本
	Async        bool   `mapstructure:"async"`         // 是否异步发送
}

// KafkaConsumerCfg 消费者参数。
type KafkaConsumerCfg struct {
	GroupID     string   `mapstructure:"group_id"`
	Topics      []string `mapstructure:"topics"`
	MinBytes    int      `mapstructure:"min_bytes"`    // 单次拉取最小字节
	MaxBytes    int      `mapstructure:"max_bytes"`    // 单次拉取最大字节
	StartOffset int64    `mapstructure:"start_offset"` // -1=最新 -2=最早
}

// Load 从指定路径读取配置文件，并支持环境变量覆盖（下划线分隔，例如 APP_PORT）。
// 全局单例，多次调用仅首次生效。
func Load(path string) (*Config, error) {
	var loadErr error
	once.Do(func() {
		v := viper.New()
		v.SetConfigFile(path)
		v.AutomaticEnv()
		v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

		if err := v.ReadInConfig(); err != nil {
			loadErr = fmt.Errorf("读取配置文件失败: %w", err)
			return
		}

		cfg := &Config{}
		if err := v.Unmarshal(cfg); err != nil {
			loadErr = fmt.Errorf("反序列化配置失败: %w", err)
			return
		}
		globalConfig = cfg
	})
	return globalConfig, loadErr
}

// Get 返回全局配置实例，须在 Load 之后调用。
func Get() *Config {
	return globalConfig
}
