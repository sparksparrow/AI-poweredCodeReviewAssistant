package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/sirupsen/logrus"
)

type Consumer struct {
	reader *kafka.Reader
	topic  string
	group  string
}

type ConsumerConfig struct {
	Brokers []string
	Topic   string
	GroupID string
}

type MessageHandler func(ctx context.Context, message kafka.Message) error

type ConsumerMessage struct {
	Key       string                 `json:"key"`
	Value     map[string]interface{} `json:"value"`
	Headers   map[string]string      `json:"headers"`
	Timestamp time.Time              `json:"timestamp"`
	Offset    int64                  `json:"offset"`
	Partition int                    `json:"partition"`
}

func NewConsumer(config ConsumerConfig) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  config.Brokers,
		Topic:    config.Topic,
		GroupID:  config.GroupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
		MaxWait:  1 * time.Second,
	})

	return &Consumer{
		reader: reader,
		topic:  config.Topic,
		group:  config.GroupID,
	}
}

func (c *Consumer) Consume(ctx context.Context, handler MessageHandler) error {
	logrus.WithFields(logrus.Fields{
		"topic": c.topic,
		"group": c.group,
	}).Info("Starting kafka consumer")

	for {
		select {
		case <-ctx.Done():
			logrus.Info("Consumer context cancelled, stopping...")
			return ctx.Err()
		default:
			// Read message
			message, err := c.reader.ReadMessage(ctx)
			if err != nil {
				logrus.WithError(err).Error("Failed to read message from kafka")
				continue
			}

			// Process message
			if err := handler(ctx, message); err != nil {
				logrus.WithError(err).Error("Failed to process message")
				// Continue processing other messages even if one fails
				continue
			}

			// Commit offset
			if err := c.reader.CommitMessages(ctx, message); err != nil {
				logrus.WithError(err).Error("Failed to commit message offset")
			}
		}
	}
}

func (c *Consumer) ConsumeBatch(ctx context.Context, batchSize int, handler func(ctx context.Context, messages []kafka.Message) error) error {
	logrus.WithFields(logrus.Fields{
		"topic":     c.topic,
		"group":     c.group,
		"batchSize": batchSize,
	}).Info("Starting kafka batch consumer")

	for {
		select {
		case <-ctx.Done():
			logrus.Info("Batch consumer context cancelled, stopping...")
			return ctx.Err()
		default:
			// Read batch of messages
			messages := make([]kafka.Message, 0, batchSize)

			for i := 0; i < batchSize; i++ {
				message, err := c.reader.ReadMessage(ctx)
				if err != nil {
					if err == context.DeadlineExceeded || err == context.Canceled {
						break
					}
					logrus.WithError(err).Error("Failed to read message from kafka")
					break
				}
				messages = append(messages, message)
			}

			if len(messages) == 0 {
				continue
			}

			// Process batch
			if err := handler(ctx, messages); err != nil {
				logrus.WithError(err).Error("Failed to process message batch")
				continue
			}

			// Commit batch
			if err := c.reader.CommitMessages(ctx, messages...); err != nil {
				logrus.WithError(err).Error("Failed to commit message batch")
			}
		}
	}
}

func (c *Consumer) ParseMessage(message kafka.Message) (*ConsumerMessage, error) {
	// Parse value as JSON
	var value map[string]interface{}
	if err := json.Unmarshal(message.Value, &value); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message value: %w", err)
	}

	// Parse headers
	headers := make(map[string]string)
	for _, header := range message.Headers {
		headers[header.Key] = string(header.Value)
	}

	return &ConsumerMessage{
		Key:       string(message.Key),
		Value:     value,
		Headers:   headers,
		Timestamp: message.Time,
		Offset:    message.Offset,
		Partition: message.Partition,
	}, nil
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}

// Utility functions for common message types
func ParseUserEvent(message kafka.Message) (*UserEvent, error) {
	consumer := &Consumer{}
	consumerMsg, err := consumer.ParseMessage(message)
	if err != nil {
		return nil, err
	}

	eventType, exists := consumerMsg.Headers["event_type"]
	if !exists {
		return nil, fmt.Errorf("missing event_type header")
	}

	return &UserEvent{
		UserID:    consumerMsg.Key,
		EventType: eventType,
		Data:      consumerMsg.Value,
		Timestamp: consumerMsg.Timestamp,
	}, nil
}

func ParseCodeAnalysisEvent(message kafka.Message) (*CodeAnalysisEvent, error) {
	consumer := &Consumer{}
	consumerMsg, err := consumer.ParseMessage(message)
	if err != nil {
		return nil, err
	}

	eventType, exists := consumerMsg.Headers["event_type"]
	if !exists {
		return nil, fmt.Errorf("missing event_type header")
	}

	return &CodeAnalysisEvent{
		AnalysisID: consumerMsg.Key,
		EventType:  eventType,
		Data:       consumerMsg.Value,
		Timestamp:  consumerMsg.Timestamp,
	}, nil
}

func ParseNotificationEvent(message kafka.Message) (*NotificationEvent, error) {
	consumer := &Consumer{}
	consumerMsg, err := consumer.ParseMessage(message)
	if err != nil {
		return nil, err
	}

	eventType, exists := consumerMsg.Headers["event_type"]
	if !exists {
		return nil, fmt.Errorf("missing event_type header")
	}

	return &NotificationEvent{
		UserID:           consumerMsg.Key,
		NotificationType: eventType,
		Data:             consumerMsg.Value,
		Timestamp:        consumerMsg.Timestamp,
	}, nil
}

// Event types
type UserEvent struct {
	UserID    string                 `json:"user_id"`
	EventType string                 `json:"event_type"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

type CodeAnalysisEvent struct {
	AnalysisID string                 `json:"analysis_id"`
	EventType  string                 `json:"event_type"`
	Data       map[string]interface{} `json:"data"`
	Timestamp  time.Time              `json:"timestamp"`
}

type NotificationEvent struct {
	UserID           string                 `json:"user_id"`
	NotificationType string                 `json:"notification_type"`
	Data             map[string]interface{} `json:"data"`
	Timestamp        time.Time              `json:"timestamp"`
}
