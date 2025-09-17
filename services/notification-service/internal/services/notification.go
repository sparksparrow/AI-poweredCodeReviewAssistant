package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ai-code-review-assistant/pkg/database"
	"github.com/ai-code-review-assistant/pkg/kafka"
	"github.com/ai-code-review-assistant/services/notification-service/internal/models"
	kafkago "github.com/segmentio/kafka-go"
	"github.com/sirupsen/logrus"
)

type NotificationService struct {
	db       *database.PostgresDB
	smtpHost string
	smtpPort string
	smtpUser string
	smtpPass string
}

func NewNotificationService(db *database.PostgresDB, smtpHost, smtpPort, smtpUser, smtpPass string) *NotificationService {
	return &NotificationService{
		db:       db,
		smtpHost: smtpHost,
		smtpPort: smtpPort,
		smtpUser: smtpUser,
		smtpPass: smtpPass,
	}
}

func (s *NotificationService) SendNotification(userID, notificationType, title, message, priority, channel string, metadata map[string]interface{}) (*models.Notification, error) {
	// Create notification
	notification := models.NewNotification(userID, models.NotificationType(notificationType), title, message)

	if priority != "" {
		notification.SetPriority(models.NotificationPriority(priority))
	}

	if channel != "" {
		notification.SetChannel(models.NotificationChannel(channel))
	}

	if metadata != nil {
		notification.Metadata = metadata
	}

	// Save to database
	query := `
		INSERT INTO notifications (id, user_id, type, title, message, priority, channel, is_read, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	metadataJSON, err := json.Marshal(notification.Metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal metadata: %w", err)
	}

	_, err = s.db.Exec(query,
		notification.ID,
		notification.UserID,
		notification.Type,
		notification.Title,
		notification.Message,
		notification.Priority,
		notification.Channel,
		notification.IsRead,
		string(metadataJSON),
		notification.CreatedAt,
		notification.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	// Send notification via appropriate channel
	err = s.sendNotificationViaChannel(notification)
	if err != nil {
		logrus.Errorf("Failed to send notification via channel: %v", err)
	}

	return notification, nil
}

func (s *NotificationService) GetNotification(id string) (*models.Notification, error) {
	query := `
		SELECT id, user_id, type, title, message, priority, channel, is_read, metadata, created_at, updated_at
		FROM notifications
		WHERE id = $1
	`

	var metadataJSON sql.NullString
	notification := &models.Notification{}

	err := s.db.QueryRow(query, id).Scan(
		&notification.ID,
		&notification.UserID,
		&notification.Type,
		&notification.Title,
		&notification.Message,
		&notification.Priority,
		&notification.Channel,
		&notification.IsRead,
		&metadataJSON,
		&notification.CreatedAt,
		&notification.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("notification not found")
		}
		return nil, fmt.Errorf("failed to get notification: %w", err)
	}

	// Parse metadata if it exists
	if metadataJSON.Valid && metadataJSON.String != "" {
		var metadata map[string]interface{}
		if err := json.Unmarshal([]byte(metadataJSON.String), &metadata); err != nil {
			logrus.Errorf("Failed to parse notification metadata: %v", err)
		} else {
			notification.Metadata = metadata
		}
	}

	return notification, nil
}

func (s *NotificationService) ListNotifications(userID string, page, pageSize int, unreadOnly bool) ([]*models.Notification, int, error) {
	offset := (page - 1) * pageSize

	// Build query conditions
	whereClause := "WHERE user_id = $1"
	args := []interface{}{userID}
	argIndex := 2

	if unreadOnly {
		whereClause += fmt.Sprintf(" AND is_read = $%d", argIndex)
		args = append(args, false)
		argIndex++
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM notifications %s", whereClause)
	var total int
	err := s.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count notifications: %w", err)
	}

	// Get notifications
	query := fmt.Sprintf(`
		SELECT id, user_id, type, title, message, priority, channel, is_read, metadata, created_at, updated_at
		FROM notifications
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, pageSize, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list notifications: %w", err)
	}
	defer rows.Close()

	var notifications []*models.Notification
	for rows.Next() {
		notification := &models.Notification{}
		var metadataJSON sql.NullString

		err := rows.Scan(
			&notification.ID,
			&notification.UserID,
			&notification.Type,
			&notification.Title,
			&notification.Message,
			&notification.Priority,
			&notification.Channel,
			&notification.IsRead,
			&metadataJSON,
			&notification.CreatedAt,
			&notification.UpdatedAt,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan notification: %w", err)
		}

		// Parse metadata if it exists
		if metadataJSON.Valid && metadataJSON.String != "" {
			var metadata map[string]interface{}
			if err := json.Unmarshal([]byte(metadataJSON.String), &metadata); err != nil {
				logrus.Errorf("Failed to parse notification metadata: %v", err)
			} else {
				notification.Metadata = metadata
			}
		}

		notifications = append(notifications, notification)
	}

	return notifications, total, nil
}

func (s *NotificationService) MarkAsRead(id string) error {
	query := `
		UPDATE notifications
		SET is_read = true, updated_at = $1
		WHERE id = $2
	`

	result, err := s.db.Exec(query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to mark notification as read: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("notification not found")
	}

	return nil
}

func (s *NotificationService) DeleteNotification(id string) error {
	query := "DELETE FROM notifications WHERE id = $1"

	result, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete notification: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("notification not found")
	}

	return nil
}

func (s *NotificationService) HandleEvent(ctx context.Context, message kafkago.Message) error {
	// Parse the event
	userEvent, err := kafka.ParseUserEvent(message)
	if err != nil {
		logrus.Errorf("Failed to parse user event: %v", err)
		return err
	}

	// Handle different event types
	switch userEvent.EventType {
	case "user_registered":
		return s.handleUserRegistered(userEvent)
	case "user_logged_in":
		return s.handleUserLoggedIn(userEvent)
	case "user_profile_updated":
		return s.handleUserProfileUpdated(userEvent)
	case "user_password_changed":
		return s.handleUserPasswordChanged(userEvent)
	case "user_deleted":
		return s.handleUserDeleted(userEvent)
	default:
		logrus.Debugf("Unhandled event type: %s", userEvent.EventType)
		return nil
	}
}

func (s *NotificationService) handleUserRegistered(event *kafka.UserEvent) error {
	_, err := s.SendNotification(
		event.UserID,
		string(models.TypeSuccess),
		"Welcome to AI Code Review Assistant!",
		"Your account has been successfully created. You can now start analyzing your code.",
		string(models.PriorityMedium),
		string(models.ChannelEmail),
		map[string]interface{}{
			"event_type": "user_registered",
			"username":   event.Data["username"],
		},
	)
	return err
}

func (s *NotificationService) handleUserLoggedIn(event *kafka.UserEvent) error {
	// Don't send notification for every login, just log it
	logrus.Infof("User %s logged in at %v", event.UserID, event.Timestamp)
	return nil
}

func (s *NotificationService) handleUserProfileUpdated(event *kafka.UserEvent) error {
	_, err := s.SendNotification(
		event.UserID,
		string(models.TypeInfo),
		"Profile Updated",
		"Your profile has been successfully updated.",
		string(models.PriorityLow),
		string(models.ChannelInApp),
		map[string]interface{}{
			"event_type": "user_profile_updated",
		},
	)
	return err
}

func (s *NotificationService) handleUserPasswordChanged(event *kafka.UserEvent) error {
	_, err := s.SendNotification(
		event.UserID,
		string(models.TypeInfo),
		"Password Changed",
		"Your password has been successfully changed. If this wasn't you, please contact support immediately.",
		string(models.PriorityHigh),
		string(models.ChannelEmail),
		map[string]interface{}{
			"event_type": "user_password_changed",
		},
	)
	return err
}

func (s *NotificationService) handleUserDeleted(event *kafka.UserEvent) error {
	// Send final notification before account deletion
	_, err := s.SendNotification(
		event.UserID,
		string(models.TypeInfo),
		"Account Deleted",
		"Your account has been successfully deleted. Thank you for using AI Code Review Assistant.",
		string(models.PriorityMedium),
		string(models.ChannelEmail),
		map[string]interface{}{
			"event_type": "user_deleted",
		},
	)
	return err
}

func (s *NotificationService) sendNotificationViaChannel(notification *models.Notification) error {
	switch notification.Channel {
	case models.ChannelEmail:
		return s.sendEmail(notification)
	case models.ChannelInApp:
		// Already saved to database, no additional action needed
		return nil
	case models.ChannelPush:
		return s.sendPushNotification(notification)
	case models.ChannelSMS:
		return s.sendSMS(notification)
	case models.ChannelWebhook:
		return s.sendWebhook(notification)
	default:
		return fmt.Errorf("unsupported notification channel: %s", notification.Channel)
	}
}

func (s *NotificationService) sendEmail(notification *models.Notification) error {
	// TODO: Implement email sending using SMTP
	logrus.Infof("Sending email notification to user %s: %s", notification.UserID, notification.Title)
	return nil
}

func (s *NotificationService) sendPushNotification(notification *models.Notification) error {
	// TODO: Implement push notification sending
	logrus.Infof("Sending push notification to user %s: %s", notification.UserID, notification.Title)
	return nil
}

func (s *NotificationService) sendSMS(notification *models.Notification) error {
	// TODO: Implement SMS sending
	logrus.Infof("Sending SMS notification to user %s: %s", notification.UserID, notification.Title)
	return nil
}

func (s *NotificationService) sendWebhook(notification *models.Notification) error {
	// TODO: Implement webhook notification
	logrus.Infof("Sending webhook notification to user %s: %s", notification.UserID, notification.Title)
	return nil
}
