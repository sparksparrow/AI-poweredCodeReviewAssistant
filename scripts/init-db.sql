-- Create databases for each service
CREATE DATABASE api_gateway;
CREATE DATABASE user_service;
CREATE DATABASE code_analysis_service;
CREATE DATABASE notification_service;

-- Create users for each service
CREATE USER api_gateway_user WITH PASSWORD 'api_gateway_password';
CREATE USER user_service_user WITH PASSWORD 'user_service_password';
CREATE USER code_analysis_user WITH PASSWORD 'code_analysis_password';
CREATE USER notification_user WITH PASSWORD 'notification_password';

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE api_gateway TO api_gateway_user;
GRANT ALL PRIVILEGES ON DATABASE user_service TO user_service_user;
GRANT ALL PRIVILEGES ON DATABASE code_analysis_service TO code_analysis_user;
GRANT ALL PRIVILEGES ON DATABASE notification_service TO notification_user;

-- Grant connection privileges
GRANT CONNECT ON DATABASE api_gateway TO api_gateway_user;
GRANT CONNECT ON DATABASE user_service TO user_service_user;
GRANT CONNECT ON DATABASE code_analysis_service TO code_analysis_user;
GRANT CONNECT ON DATABASE notification_service TO notification_user;
