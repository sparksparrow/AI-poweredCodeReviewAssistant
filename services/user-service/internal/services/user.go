package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ai-code-review-assistant/pkg/auth"
	"github.com/ai-code-review-assistant/pkg/database"
	"github.com/ai-code-review-assistant/pkg/kafka"
	"github.com/ai-code-review-assistant/services/user-service/internal/models"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	db          *database.PostgresDB
	authService *auth.JWTManager
	producer    *kafka.Producer
}

func NewUserService(db *database.PostgresDB, authService *auth.JWTManager, producer *kafka.Producer) *UserService {
	return &UserService{
		db:          db,
		authService: authService,
		producer:    producer,
	}
}

func (s *UserService) Register(username, email, password string) (*models.User, error) {
	// Check if user already exists
	existingUser, err := s.GetUserByEmail(email)
	if err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", email)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := models.NewUser(username, email, string(hashedPassword))

	// Save to database
	query := `
		INSERT INTO users (id, username, email, password, full_name, bio, roles, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	rolesJSON, err := json.Marshal(user.Roles)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal roles: %w", err)
	}

	_, err = s.db.Exec(query,
		user.ID,
		user.Username,
		user.Email,
		user.Password,
		user.FullName,
		user.Bio,
		string(rolesJSON),
		user.IsActive,
		user.CreatedAt,
		user.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Publish event
	event := map[string]interface{}{
		"user_id":    user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"created_at": user.CreatedAt,
	}

	err = s.producer.PublishUserEvent(context.Background(), user.ID, "user_registered", event)
	if err != nil {
		logrus.Errorf("Failed to publish user registered event: %v", err)
	}

	// Clear password from response
	user.Password = ""
	return user, nil
}

func (s *UserService) Login(email, password string) (*models.User, string, string, error) {
	user, err := s.GetUserByEmail(email)
	if err != nil {
		return nil, "", "", fmt.Errorf("invalid credentials")
	}

	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, "", "", fmt.Errorf("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, "", "", fmt.Errorf("account is deactivated")
	}

	// Generate tokens
	accessToken, err := s.authService.Generate(user.ID, user.Email, user.Username, user.Roles)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.authService.Generate(user.ID, user.Email, user.Username, user.Roles)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Publish event
	event := map[string]interface{}{
		"user_id":  user.ID,
		"username": user.Username,
		"email":    user.Email,
		"login_at": time.Now(),
	}

	err = s.producer.PublishUserEvent(context.Background(), user.ID, "user_logged_in", event)
	if err != nil {
		logrus.Errorf("Failed to publish user logged in event: %v", err)
	}

	// Clear password from response
	user.Password = ""
	return user, accessToken, refreshToken, nil
}

func (s *UserService) RefreshToken(refreshToken string) (*models.User, string, error) {
	claims, err := s.authService.Verify(refreshToken)
	if err != nil {
		return nil, "", fmt.Errorf("invalid refresh token")
	}

	user, err := s.GetUserByID(claims.UserID)
	if err != nil {
		return nil, "", fmt.Errorf("user not found")
	}

	if !user.IsActive {
		return nil, "", fmt.Errorf("account is deactivated")
	}

	// Generate new access token
	accessToken, err := s.authService.Generate(user.ID, user.Email, user.Username, user.Roles)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate access token: %w", err)
	}

	// Clear password from response
	user.Password = ""
	return user, accessToken, nil
}

func (s *UserService) GetUserByID(id string) (*models.User, error) {
	query := `
		SELECT id, username, email, password, full_name, bio, roles, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var rolesJSON string
	user := &models.User{}

	err := s.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.FullName,
		&user.Bio,
		&rolesJSON,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Parse roles
	if err := json.Unmarshal([]byte(rolesJSON), &user.Roles); err != nil {
		return nil, fmt.Errorf("failed to parse roles: %w", err)
	}

	return user, nil
}

func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	query := `
		SELECT id, username, email, password, full_name, bio, roles, is_active, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var rolesJSON string
	user := &models.User{}

	err := s.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.FullName,
		&user.Bio,
		&rolesJSON,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Parse roles
	if err := json.Unmarshal([]byte(rolesJSON), &user.Roles); err != nil {
		return nil, fmt.Errorf("failed to parse roles: %w", err)
	}

	return user, nil
}

func (s *UserService) UpdateProfile(userID, username, email, fullName, bio string) (*models.User, error) {
	query := `
		UPDATE users
		SET username = $1, email = $2, full_name = $3, bio = $4, updated_at = $5
		WHERE id = $6
	`

	_, err := s.db.Exec(query, username, email, fullName, bio, time.Now(), userID)
	if err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	// Get updated user
	user, err := s.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	// Publish event
	event := map[string]interface{}{
		"user_id":    user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"updated_at": user.UpdatedAt,
	}

	err = s.producer.PublishUserEvent(context.Background(), user.ID, "user_profile_updated", event)
	if err != nil {
		logrus.Errorf("Failed to publish user profile updated event: %v", err)
	}

	// Clear password from response
	user.Password = ""
	return user, nil
}

func (s *UserService) ChangePassword(userID, currentPassword, newPassword string) error {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}

	// Verify current password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(currentPassword))
	if err != nil {
		return fmt.Errorf("current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// Update password
	query := `
		UPDATE users
		SET password = $1, updated_at = $2
		WHERE id = $3
	`

	_, err = s.db.Exec(query, string(hashedPassword), time.Now(), userID)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Publish event
	event := map[string]interface{}{
		"user_id":    user.ID,
		"changed_at": time.Now(),
	}

	err = s.producer.PublishUserEvent(context.Background(), user.ID, "user_password_changed", event)
	if err != nil {
		logrus.Errorf("Failed to publish user password changed event: %v", err)
	}

	return nil
}

func (s *UserService) ListUsers(page, pageSize int) ([]*models.User, int, error) {
	offset := (page - 1) * pageSize

	// Count total
	countQuery := "SELECT COUNT(*) FROM users"
	var total int
	err := s.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// Get users
	query := `
		SELECT id, username, email, password, full_name, bio, roles, is_active, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := s.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		var rolesJSON string

		err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Email,
			&user.Password,
			&user.FullName,
			&user.Bio,
			&rolesJSON,
			&user.IsActive,
			&user.CreatedAt,
			&user.UpdatedAt,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan user: %w", err)
		}

		// Parse roles
		if err := json.Unmarshal([]byte(rolesJSON), &user.Roles); err != nil {
			return nil, 0, fmt.Errorf("failed to parse roles: %w", err)
		}

		// Clear password from response
		user.Password = ""
		users = append(users, user)
	}

	return users, total, nil
}

func (s *UserService) UpdateUserRoles(userID string, roles []string) (*models.User, error) {
	rolesJSON, err := json.Marshal(roles)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal roles: %w", err)
	}

	query := `
		UPDATE users
		SET roles = $1, updated_at = $2
		WHERE id = $3
	`

	_, err = s.db.Exec(query, string(rolesJSON), time.Now(), userID)
	if err != nil {
		return nil, fmt.Errorf("failed to update user roles: %w", err)
	}

	// Get updated user
	user, err := s.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	// Publish event
	event := map[string]interface{}{
		"user_id":    user.ID,
		"roles":      user.Roles,
		"updated_at": user.UpdatedAt,
	}

	err = s.producer.PublishUserEvent(context.Background(), user.ID, "user_roles_updated", event)
	if err != nil {
		logrus.Errorf("Failed to publish user roles updated event: %v", err)
	}

	// Clear password from response
	user.Password = ""
	return user, nil
}

func (s *UserService) DeleteUser(userID string) error {
	// Get user before deletion for event
	user, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}

	query := "DELETE FROM users WHERE id = $1"

	result, err := s.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}

	// Publish event
	event := map[string]interface{}{
		"user_id":    user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"deleted_at": time.Now(),
	}

	err = s.producer.PublishUserEvent(context.Background(), user.ID, "user_deleted", event)
	if err != nil {
		logrus.Errorf("Failed to publish user deleted event: %v", err)
	}

	return nil
}
