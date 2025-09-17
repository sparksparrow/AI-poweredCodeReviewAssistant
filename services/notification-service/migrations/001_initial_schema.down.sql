-- Notification Service rollback migration
DROP INDEX IF EXISTS idx_user_notification_preferences_user_id;
DROP INDEX IF EXISTS idx_notification_templates_is_active;
DROP INDEX IF EXISTS idx_notification_templates_type;
DROP INDEX IF EXISTS idx_notification_templates_name;
DROP INDEX IF EXISTS idx_notifications_created_at;
DROP INDEX IF EXISTS idx_notifications_is_read;
DROP INDEX IF EXISTS idx_notifications_priority;
DROP INDEX IF EXISTS idx_notifications_type;
DROP INDEX IF EXISTS idx_notifications_user_id;

DROP TABLE IF EXISTS user_notification_preferences;
DROP TABLE IF EXISTS notification_templates;
DROP TABLE IF EXISTS notifications;
