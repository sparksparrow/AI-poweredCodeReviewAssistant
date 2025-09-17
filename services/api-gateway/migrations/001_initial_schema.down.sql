-- API Gateway rollback migration
DROP INDEX IF EXISTS idx_api_keys_is_active;
DROP INDEX IF EXISTS idx_api_keys_service_name;
DROP INDEX IF EXISTS idx_rate_limits_expires_at;
DROP INDEX IF EXISTS idx_rate_limits_key;

DROP TABLE IF EXISTS api_keys;
DROP TABLE IF EXISTS rate_limits;
