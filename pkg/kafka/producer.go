package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"

	"github.com/example/gin-boilerplate/config"
	"github.com/example/gin-boilerplate/pkg/logger"
)

// Producer 封装 kafka.Writer，提供发布消息的便捷方法。
type Producer struct {
	writer *kafka.Writer
	cfg    *config.KafkaConfig
}

// NewProducer 创建一个连接到默认 Topic 的 Producer。
// 启用批量发送、Snappy 压缩和自动重试（最多 3 次）。
func NewProducer(cfg *config.KafkaConfig) *Producer {
	w := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Topic:        cfg.Producer.Topic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    cfg.Producer.BatchSize,
		BatchTimeout: time.Duration(cfg.Producer.BatchTimeout) * time.Millisecond,
		RequiredAcks: kafka.RequiredAcks(cfg.Producer.RequiredAcks),
		Async:        cfg.Producer.Async,
		MaxAttempts:  3,        // 瞬时故障自动重试次数
		Compression:  kafka.Snappy, // Snappy 压缩，兼顾速度与压缩比
	}

	logger.Info("Kafka 生产者就绪",
		zap.Strings("brokers", cfg.Brokers),
		zap.String("默认topic", cfg.Producer.Topic),
	)
	return &Producer{writer: w, cfg: cfg}
}

// Publish 向默认 Topic 发送单条消息。
func (p *Producer) Publish(ctx context.Context, key, value []byte) error {
	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: value,
		Time:  time.Now(),
	})
}

// PublishBatch 向默认 Topic 批量发送消息，一次网络请求完成。
func (p *Producer) PublishBatch(ctx context.Context, messages []kafka.Message) error {
	return p.writer.WriteMessages(ctx, messages...)
}

// PublishToTopic 向任意 Topic 发送单条消息，内部使用一次性 Writer。
// 高吞吐场景建议为目标 Topic 单独创建 Producer 实例。
func (p *Producer) PublishToTopic(ctx context.Context, topic string, key, value []byte) error {
	w := &kafka.Writer{
		Addr:        kafka.TCP(p.cfg.Brokers...),
		Topic:       topic,
		Balancer:    &kafka.LeastBytes{},
		MaxAttempts: 3,
		Compression: kafka.Snappy,
	}
	defer func() {
		if err := w.Close(); err != nil {
			logger.Warn("关闭一次性 Kafka Writer 失败", zap.Error(err))
		}
	}()

	return w.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: value,
		Time:  time.Now(),
	})
}

// Stats 返回当前 Writer 的运行统计数据，可用于监控指标上报。
func (p *Producer) Stats() kafka.WriterStats {
	return p.writer.Stats()
}

// Close 刷新未发送的消息并关闭 Writer。进程退出前必须调用。
func (p *Producer) Close() error {
	if err := p.writer.Close(); err != nil {
		return fmt.Errorf("关闭 Kafka 生产者: %w", err)
	}
	logger.Info("Kafka 生产者已关闭")
	return nil
}
