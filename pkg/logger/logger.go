package logger

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/example/gin-boilerplate/config"
)

var (
	global *zap.Logger
	once   sync.Once
)

// Init 初始化全局 Logger。多次调用只有第一次生效（单例）。
func Init(cfg *config.LogConfig) (*zap.Logger, error) {
	var initErr error
	once.Do(func() {
		l, err := build(cfg)
		if err != nil {
			initErr = err
			return
		}
		global = l
		zap.ReplaceGlobals(l)
	})
	return global, initErr
}

func build(cfg *config.LogConfig) (*zap.Logger, error) {
	level := parseLevel(cfg.Level)
	encoder := buildEncoder(cfg)
	writers := buildWriteSyncers(cfg)

	core := zapcore.NewCore(
		encoder,
		zapcore.NewMultiWriteSyncer(writers...),
		level,
	)

	return zap.New(core,
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel), // Error 及以上级别附加堆栈
	), nil
}

// parseLevel 将配置字符串转换为 zapcore.Level。未识别的值默认 Info。
func parseLevel(l string) zapcore.Level {
	switch l {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "dpanic":
		return zapcore.DPanicLevel
	case "panic":
		return zapcore.PanicLevel
	case "fatal":
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

// buildEncoder 根据 format 配置选择 JSON 或 Console 格式。
// Console 模式在终端输出带颜色的人类可读日志，适合开发环境。
// JSON 模式适合生产环境，方便 ELK / Loki 等日志系统解析。
func buildEncoder(cfg *config.LogConfig) zapcore.Encoder {
	ec := zap.NewProductionEncoderConfig()
	ec.TimeKey = "time"
	ec.LevelKey = "level"
	ec.NameKey = "logger"
	ec.CallerKey = "caller"
	ec.MessageKey = "msg"
	ec.StacktraceKey = "stacktrace"
	ec.EncodeTime = zapcore.ISO8601TimeEncoder
	ec.EncodeDuration = zapcore.StringDurationEncoder

	if cfg.Format == "console" {
		ec.EncodeLevel = zapcore.CapitalColorLevelEncoder
		ec.EncodeCaller = zapcore.ShortCallerEncoder
		return zapcore.NewConsoleEncoder(ec)
	}

	// 生产环境默认 JSON
	ec.EncodeLevel = zapcore.LowercaseLevelEncoder
	ec.EncodeCaller = zapcore.ShortCallerEncoder
	return zapcore.NewJSONEncoder(ec)
}

// buildWriteSyncers 根据 output 配置决定日志写入目标：
//   - stdout：仅写标准输出
//   - file：仅写文件（需启用 file.enabled）
//   - both（默认）：同时写标准输出和文件
func buildWriteSyncers(cfg *config.LogConfig) []zapcore.WriteSyncer {
	var writers []zapcore.WriteSyncer

	switch cfg.Output {
	case "file":
		if cfg.File.Enabled {
			writers = append(writers, fileWriteSyncer(cfg))
		}
	case "both":
		writers = append(writers, zapcore.AddSync(os.Stdout))
		if cfg.File.Enabled {
			writers = append(writers, fileWriteSyncer(cfg))
		}
	default: // stdout
		writers = append(writers, zapcore.AddSync(os.Stdout))
	}

	if len(writers) == 0 {
		writers = append(writers, zapcore.AddSync(os.Stdout))
	}
	return writers
}

// fileWriteSyncer 使用 lumberjack 创建支持日志轮转的文件 WriteSyncer。
func fileWriteSyncer(cfg *config.LogConfig) zapcore.WriteSyncer {
	return zapcore.AddSync(&lumberjack.Logger{
		Filename:   cfg.File.Path,       // 日志文件路径
		MaxSize:    cfg.File.MaxSize,    // 单文件最大 MB
		MaxBackups: cfg.File.MaxBackups, // 最多保留备份数量
		MaxAge:     cfg.File.MaxAge,     // 文件最多保留天数
		Compress:   cfg.File.Compress,   // 是否 gzip 压缩旧文件
		LocalTime:  true,                // 文件名使用本地时间
	})
}

// Get 返回全局 Logger。若 Init 未调用则返回默认生产级 Logger。
func Get() *zap.Logger {
	if global == nil {
		l, _ := zap.NewProduction()
		return l
	}
	return global
}

// Named 返回带名称标签的子 Logger，适合区分不同模块的日志。
func Named(name string) *zap.Logger {
	return Get().Named(name)
}

// With 返回预置字段的 Logger，避免在每条日志中重复写公共字段。
func With(fields ...zap.Field) *zap.Logger {
	return Get().With(fields...)
}

func Debug(msg string, fields ...zap.Field) { Get().Debug(msg, fields...) }
func Info(msg string, fields ...zap.Field)  { Get().Info(msg, fields...) }
func Warn(msg string, fields ...zap.Field)  { Get().Warn(msg, fields...) }
func Error(msg string, fields ...zap.Field) { Get().Error(msg, fields...) }
func Fatal(msg string, fields ...zap.Field) { Get().Fatal(msg, fields...) }

// Sync 刷新缓冲区中的日志，进程退出前必须调用（建议 defer logger.Sync()）。
func Sync() error {
	if global != nil {
		return global.Sync()
	}
	return nil
}
