package kafka

import (
	"context"
	"fmt"
	"sync"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"

	"github.com/example/gin-boilerplate/config"
	"github.com/example/gin-boilerplate/pkg/logger"
)

// HandlerFunc 处理单条 Kafka 消息的回调函数。
// 返回 nil 表示处理成功，框架将自动提交 offset；
// 返回非 nil 错误则跳过提交，消息将被重新投递（至少一次语义）。
type HandlerFunc func(ctx context.Context, msg kafka.Message) error

// Consumer 为每个订阅的 Topic 维护一个 kafka.Reader，
// 并在独立 goroutine 中将消息分发给注册的 HandlerFunc。
type Consumer struct {
	readers map[string]*kafka.Reader
	cfg     *config.KafkaConfig
	mu      sync.Mutex
}

// NewConsumer 根据配置中的 Topics 列表创建对应的 Reader。
func NewConsumer(cfg *config.KafkaConfig) *Consumer {
	readers := make(map[string]*kafka.Reader, len(cfg.Consumer.Topics))

	for _, topic := range cfg.Consumer.Topics {
		readers[topic] = kafka.NewReader(kafka.ReaderConfig{
			Brokers:     cfg.Brokers,
			Topic:       topic,
			GroupID:     cfg.Consumer.GroupID,
			MinBytes:    cfg.Consumer.MinBytes,
			MaxBytes:    cfg.Consumer.MaxBytes,
			StartOffset: cfg.Consumer.StartOffset,
			// 手动提交 offset，确保消息被成功处理后再提交
			CommitInterval: 0,
		})
		logger.Info("Kafka 消费者 Reader 已创建",
			zap.String("topic", topic),
			zap.String("消费组", cfg.Consumer.GroupID),
		)
	}

	return &Consumer{readers: readers, cfg: cfg}
}

// Subscribe 为指定 Topic 注册处理函数，并在后台 goroutine 中开始消费。
// ctx 取消时，goroutine 将优雅退出。
//
// 消息处理语义：handler 返回 nil → 提交 offset；返回 error → 记录日志并继续。
func (c *Consumer) Subscribe(ctx context.Context, topic string, handler HandlerFunc) error {
	c.mu.Lock()
	r, ok := c.readers[topic]
	c.mu.Unlock()

	if !ok {
		return fmt.Errorf("Topic %q 未注册，请先在 kafka.consumer.topics 中添加", topic)
	}

	go func() {
		log := logger.With(zap.String("topic", topic), zap.String("消费组", c.cfg.Consumer.GroupID))
		log.Info("开始消费")

		for {
			msg, err := r.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					log.Info("消费者已停止（context 已取消）")
					return
				}
				log.Error("拉取消息失败", zap.Error(err))
				continue
			}

			if err := handler(ctx, msg); err != nil {
				log.Error("Handler 处理失败，跳过提交 offset",
					zap.Error(err),
					zap.Int64("offset", msg.Offset),
					zap.Int("partition", msg.Partition),
				)
				continue
			}

			if err := r.CommitMessages(ctx, msg); err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Error("提交 offset 失败", zap.Error(err), zap.Int64("offset", msg.Offset))
			}
		}
	}()

	return nil
}

// SubscribeAll 为所有已注册的 Topic 绑定同一个处理函数。
func (c *Consumer) SubscribeAll(ctx context.Context, handler HandlerFunc) error {
	for topic := range c.readers {
		if err := c.Subscribe(ctx, topic, handler); err != nil {
			return err
		}
	}
	return nil
}

// Close 优雅关闭所有 Reader。
func (c *Consumer) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for topic, r := range c.readers {
		if err := r.Close(); err != nil {
			logger.Error("关闭 Kafka Reader 失败", zap.String("topic", topic), zap.Error(err))
		}
	}
	logger.Info("Kafka 消费者已关闭")
}
