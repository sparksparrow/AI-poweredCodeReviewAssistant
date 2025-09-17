package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/sirupsen/logrus"
)

type Producer struct {
	writer *kafka.Writer
	topic  string
}

type ProducerConfig struct {
	Brokers []string
	Topic   string
}

type Message struct {
	Key       string                 `json:"key,omitempty"`
	Value     interface{}            `json:"value"`
	Headers   map[string]string      `json:"headers,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

func NewProducer(config ProducerConfig) *Producer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(config.Brokers...),
		Topic:        config.Topic,
		Balancer:     &kafka.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
		BatchSize:    100,
		Async:        true,
	}

	return &Producer{
		writer: writer,
		topic:  config.Topic,
	}
}

func (p *Producer) Publish(ctx context.Context, message Message) error {
	// Serialize message value to JSON
	valueBytes, err := json.Marshal(message.Value)
	if err != nil {
		return fmt.Errorf("failed to marshal message value: %w", err)
	}

	// Create kafka message
	kafkaMessage := kafka.Message{
		Key:   []byte(message.Key),
		Value: valueBytes,
		Time:  message.Timestamp,
	}

	// Add headers
	for key, value := range message.Headers {
		kafkaMessage.Headers = append(kafkaMessage.Headers, kafka.Header{
			Key:   key,
			Value: []byte(value),
		})
	}

	// Publish message
	err = p.writer.WriteMessages(ctx, kafkaMessage)
	if err != nil {
		return fmt.Errorf("failed to write message to kafka: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"topic":   p.topic,
		"key":     message.Key,
		"headers": message.Headers,
	}).Debug("Message published to kafka")

	return nil
}

func (p *Producer) PublishWithKey(ctx context.Context, key string, value interface{}) error {
	message := Message{
		Key:       key,
		Value:     value,
		Timestamp: time.Now(),
	}
	return p.Publish(ctx, message)
}

func (p *Producer) PublishBatch(ctx context.Context, messages []Message) error {
	kafkaMessages := make([]kafka.Message, len(messages))

	for i, msg := range messages {
		valueBytes, err := json.Marshal(msg.Value)
		if err != nil {
			return fmt.Errorf("failed to marshal message %d: %w", i, err)
		}

		kafkaMessages[i] = kafka.Message{
			Key:   []byte(msg.Key),
			Value: valueBytes,
			Time:  msg.Timestamp,
		}

		// Add headers
		for key, value := range msg.Headers {
			kafkaMessages[i].Headers = append(kafkaMessages[i].Headers, kafka.Header{
				Key:   key,
				Value: []byte(value),
			})
		}
	}

	err := p.writer.WriteMessages(ctx, kafkaMessages...)
	if err != nil {
		return fmt.Errorf("failed to write batch messages to kafka: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"topic": p.topic,
		"count": len(messages),
	}).Debug("Batch messages published to kafka")

	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}

// Convenience methods for common message types
func (p *Producer) PublishUserEvent(ctx context.Context, userID string, eventType string, data interface{}) error {
	message := Message{
		Key:   userID,
		Value: data,
		Headers: map[string]string{
			"event_type": eventType,
			"service":    "user-service",
		},
		Timestamp: time.Now(),
	}
	return p.Publish(ctx, message)
}

func (p *Producer) PublishCodeAnalysisEvent(ctx context.Context, analysisID string, eventType string, data interface{}) error {
	message := Message{
		Key:   analysisID,
		Value: data,
		Headers: map[string]string{
			"event_type": eventType,
			"service":    "code-analysis-service",
		},
		Timestamp: time.Now(),
	}
	return p.Publish(ctx, message)
}

func (p *Producer) PublishNotificationEvent(ctx context.Context, userID string, notificationType string, data interface{}) error {
	message := Message{
		Key:   userID,
		Value: data,
		Headers: map[string]string{
			"event_type": notificationType,
			"service":    "notification-service",
		},
		Timestamp: time.Now(),
	}
	return p.Publish(ctx, message)
}
