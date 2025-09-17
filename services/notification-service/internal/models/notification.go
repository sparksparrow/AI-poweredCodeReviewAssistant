package models

import (
	"time"

	"github.com/google/uuid"
)

type NotificationType string

const (
	TypeInfo     NotificationType = "info"
	TypeWarning  NotificationType = "warning"
	TypeError    NotificationType = "error"
	TypeSuccess  NotificationType = "success"
	TypeAnalysis NotificationType = "analysis"
	TypeSystem   NotificationType = "system"
)

type NotificationPriority string

const (
	PriorityLow      NotificationPriority = "low"
	PriorityMedium   NotificationPriority = "high"
	PriorityHigh     NotificationPriority = "high"
	PriorityCritical NotificationPriority = "critical"
)

type NotificationChannel string

const (
	ChannelEmail   NotificationChannel = "email"
	ChannelInApp   NotificationChannel = "in_app"
	ChannelPush    NotificationChannel = "push"
	ChannelSMS     NotificationChannel = "sms"
	ChannelWebhook NotificationChannel = "webhook"
)

type Notification struct {
	ID        string                 `json:"id" db:"id"`
	UserID    string                 `json:"user_id" db:"user_id"`
	Type      NotificationType       `json:"type" db:"type"`
	Title     string                 `json:"title" db:"title"`
	Message   string                 `json:"message" db:"message"`
	Priority  NotificationPriority   `json:"priority" db:"priority"`
	Channel   NotificationChannel    `json:"channel" db:"channel"`
	IsRead    bool                   `json:"is_read" db:"is_read"`
	Metadata  map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt time.Time              `json:"updated_at" db:"updated_at"`
}

type NotificationTemplate struct {
	ID        string               `json:"id" db:"id"`
	Name      string               `json:"name" db:"name"`
	Type      NotificationType     `json:"type" db:"type"`
	Title     string               `json:"title" db:"title"`
	Message   string               `json:"message" db:"message"`
	Priority  NotificationPriority `json:"priority" db:"priority"`
	Channel   NotificationChannel  `json:"channel" db:"channel"`
	Variables []string             `json:"variables" db:"variables"`
	IsActive  bool                 `json:"is_active" db:"is_active"`
	CreatedAt time.Time            `json:"created_at" db:"created_at"`
	UpdatedAt time.Time            `json:"updated_at" db:"updated_at"`
}

type UserNotificationPreferences struct {
	UserID       string                 `json:"user_id" db:"user_id"`
	EmailEnabled bool                   `json:"email_enabled" db:"email_enabled"`
	PushEnabled  bool                   `json:"push_enabled" db:"push_enabled"`
	InAppEnabled bool                   `json:"in_app_enabled" db:"in_app_enabled"`
	SMSEnabled   bool                   `json:"sms_enabled" db:"sms_enabled"`
	Preferences  map[string]interface{} `json:"preferences" db:"preferences"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at" db:"updated_at"`
}

func NewNotification(userID string, notificationType NotificationType, title, message string) *Notification {
	return &Notification{
		ID:        uuid.New().String(),
		UserID:    userID,
		Type:      notificationType,
		Title:     title,
		Message:   message,
		Priority:  PriorityMedium,
		Channel:   ChannelInApp,
		IsRead:    false,
		Metadata:  make(map[string]interface{}),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (n *Notification) MarkAsRead() {
	n.IsRead = true
	n.UpdatedAt = time.Now()
}

func (n *Notification) SetPriority(priority NotificationPriority) {
	n.Priority = priority
	n.UpdatedAt = time.Now()
}

func (n *Notification) SetChannel(channel NotificationChannel) {
	n.Channel = channel
	n.UpdatedAt = time.Now()
}

func (n *Notification) AddMetadata(key string, value interface{}) {
	if n.Metadata == nil {
		n.Metadata = make(map[string]interface{})
	}
	n.Metadata[key] = value
	n.UpdatedAt = time.Now()
}

func (n *Notification) IsHighPriority() bool {
	return n.Priority == PriorityHigh || n.Priority == PriorityCritical
}

func (n *Notification) ShouldSendImmediately() bool {
	return n.Priority == PriorityCritical || n.Type == TypeError
}

func NewNotificationTemplate(name string, notificationType NotificationType, title, message string) *NotificationTemplate {
	return &NotificationTemplate{
		ID:        uuid.New().String(),
		Name:      name,
		Type:      notificationType,
		Title:     title,
		Message:   message,
		Priority:  PriorityMedium,
		Channel:   ChannelInApp,
		Variables: []string{},
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (nt *NotificationTemplate) AddVariable(variable string) {
	nt.Variables = append(nt.Variables, variable)
	nt.UpdatedAt = time.Now()
}

func (nt *NotificationTemplate) Activate() {
	nt.IsActive = true
	nt.UpdatedAt = time.Now()
}

func (nt *NotificationTemplate) Deactivate() {
	nt.IsActive = false
	nt.UpdatedAt = time.Now()
}

func NewUserNotificationPreferences(userID string) *UserNotificationPreferences {
	return &UserNotificationPreferences{
		UserID:       userID,
		EmailEnabled: true,
		PushEnabled:  true,
		InAppEnabled: true,
		SMSEnabled:   false,
		Preferences:  make(map[string]interface{}),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

func (unp *UserNotificationPreferences) UpdatePreferences(preferences map[string]interface{}) {
	unp.Preferences = preferences
	unp.UpdatedAt = time.Now()
}

func (unp *UserNotificationPreferences) EnableChannel(channel NotificationChannel) {
	switch channel {
	case ChannelEmail:
		unp.EmailEnabled = true
	case ChannelPush:
		unp.PushEnabled = true
	case ChannelInApp:
		unp.InAppEnabled = true
	case ChannelSMS:
		unp.SMSEnabled = true
	}
	unp.UpdatedAt = time.Now()
}

func (unp *UserNotificationPreferences) DisableChannel(channel NotificationChannel) {
	switch channel {
	case ChannelEmail:
		unp.EmailEnabled = false
	case ChannelPush:
		unp.PushEnabled = false
	case ChannelInApp:
		unp.InAppEnabled = false
	case ChannelSMS:
		unp.SMSEnabled = false
	}
	unp.UpdatedAt = time.Now()
}

func (unp *UserNotificationPreferences) IsChannelEnabled(channel NotificationChannel) bool {
	switch channel {
	case ChannelEmail:
		return unp.EmailEnabled
	case ChannelPush:
		return unp.PushEnabled
	case ChannelInApp:
		return unp.InAppEnabled
	case ChannelSMS:
		return unp.SMSEnabled
	default:
		return false
	}
}
