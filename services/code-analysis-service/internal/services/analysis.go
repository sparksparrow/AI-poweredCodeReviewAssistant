package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ai-code-review-assistant/pkg/database"
	"github.com/ai-code-review-assistant/pkg/kafka"
	"github.com/ai-code-review-assistant/services/code-analysis-service/internal/models"
	"github.com/sirupsen/logrus"
)

type CodeAnalysisService struct {
	db         *database.PostgresDB
	llmService *LLMService
	producer   *kafka.Producer
}

func NewCodeAnalysisService(db *database.PostgresDB, llmService *LLMService, producer *kafka.Producer) *CodeAnalysisService {
	return &CodeAnalysisService{
		db:         db,
		llmService: llmService,
		producer:   producer,
	}
}

func (s *CodeAnalysisService) CreateAnalysis(repositoryURL, branch, language, userID string) (*models.CodeAnalysis, error) {
	analysis := models.NewCodeAnalysis(repositoryURL, branch, language, userID)

	query := `
		INSERT INTO code_analyses (id, repository_url, branch, language, status, user_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := s.db.Exec(query,
		analysis.ID,
		analysis.RepositoryURL,
		analysis.Branch,
		analysis.Language,
		analysis.Status,
		analysis.UserID,
		analysis.CreatedAt,
		analysis.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create analysis: %w", err)
	}

	// Publish event
	event := map[string]interface{}{
		"analysis_id":    analysis.ID,
		"repository_url": analysis.RepositoryURL,
		"branch":         analysis.Branch,
		"language":       analysis.Language,
		"user_id":        analysis.UserID,
		"status":         analysis.Status,
		"created_at":     analysis.CreatedAt,
	}

	err = s.producer.PublishCodeAnalysisEvent(context.Background(), analysis.ID, "analysis_created", event)
	if err != nil {
		logrus.Errorf("Failed to publish analysis created event: %v", err)
	}

	return analysis, nil
}

func (s *CodeAnalysisService) GetAnalysis(id string) (*models.CodeAnalysis, error) {
	query := `
		SELECT id, repository_url, branch, language, status, user_id, results, created_at, updated_at
		FROM code_analyses
		WHERE id = $1
	`

	var resultsJSON sql.NullString
	analysis := &models.CodeAnalysis{}

	err := s.db.QueryRow(query, id).Scan(
		&analysis.ID,
		&analysis.RepositoryURL,
		&analysis.Branch,
		&analysis.Language,
		&analysis.Status,
		&analysis.UserID,
		&resultsJSON,
		&analysis.CreatedAt,
		&analysis.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("analysis not found")
		}
		return nil, fmt.Errorf("failed to get analysis: %w", err)
	}

	// Parse results if they exist
	if resultsJSON.Valid && resultsJSON.String != "" {
		var results models.AnalysisResult
		if err := json.Unmarshal([]byte(resultsJSON.String), &results); err != nil {
			logrus.Errorf("Failed to parse analysis results: %v", err)
		} else {
			analysis.Results = &results
		}
	}

	return analysis, nil
}

func (s *CodeAnalysisService) ListAnalyses(userID string, page, pageSize int) ([]*models.CodeAnalysis, int, error) {
	offset := (page - 1) * pageSize

	// Count total
	countQuery := "SELECT COUNT(*) FROM code_analyses WHERE user_id = $1"
	var total int
	err := s.db.QueryRow(countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count analyses: %w", err)
	}

	// Get analyses
	query := `
		SELECT id, repository_url, branch, language, status, user_id, results, created_at, updated_at
		FROM code_analyses
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := s.db.Query(query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list analyses: %w", err)
	}
	defer rows.Close()

	var analyses []*models.CodeAnalysis
	for rows.Next() {
		analysis := &models.CodeAnalysis{}
		var resultsJSON sql.NullString

		err := rows.Scan(
			&analysis.ID,
			&analysis.RepositoryURL,
			&analysis.Branch,
			&analysis.Language,
			&analysis.Status,
			&analysis.UserID,
			&resultsJSON,
			&analysis.CreatedAt,
			&analysis.UpdatedAt,
		)

		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan analysis: %w", err)
		}

		// Parse results if they exist
		if resultsJSON.Valid && resultsJSON.String != "" {
			var results models.AnalysisResult
			if err := json.Unmarshal([]byte(resultsJSON.String), &results); err != nil {
				logrus.Errorf("Failed to parse analysis results: %v", err)
			} else {
				analysis.Results = &results
			}
		}

		analyses = append(analyses, analysis)
	}

	return analyses, total, nil
}

func (s *CodeAnalysisService) RunAnalysis(id string, files []string) error {
	analysis, err := s.GetAnalysis(id)
	if err != nil {
		return err
	}

	// Update status to running
	err = s.updateStatus(id, models.StatusRunning)
	if err != nil {
		return err
	}

	// Start analysis in goroutine
	go s.performAnalysis(analysis, files)

	return nil
}

func (s *CodeAnalysisService) performAnalysis(analysis *models.CodeAnalysis, files []string) {
	// TODO: Implement actual code fetching from repository
	// For now, we'll simulate with sample code
	sampleCode := `
package main

import "fmt"

func main() {
	var x int = 5
	var y int = 10
	var result int = x + y
	fmt.Println(result)
}
`

	// Analyze code using LLM
	result, err := s.llmService.AnalyzeCode(sampleCode, analysis.Language)
	if err != nil {
		logrus.Errorf("Failed to analyze code: %v", err)
		s.updateStatus(analysis.ID, models.StatusFailed)
		return
	}

	// Save results
	err = s.saveResults(analysis.ID, result)
	if err != nil {
		logrus.Errorf("Failed to save results: %v", err)
		s.updateStatus(analysis.ID, models.StatusFailed)
		return
	}

	// Update status to completed
	err = s.updateStatus(analysis.ID, models.StatusCompleted)
	if err != nil {
		logrus.Errorf("Failed to update status: %v", err)
	}

	// Publish completion event
	event := map[string]interface{}{
		"analysis_id":  analysis.ID,
		"status":       models.StatusCompleted,
		"completed_at": time.Now(),
	}

	err = s.producer.PublishCodeAnalysisEvent(context.Background(), analysis.ID, "analysis_completed", event)
	if err != nil {
		logrus.Errorf("Failed to publish analysis completed event: %v", err)
	}
}

func (s *CodeAnalysisService) updateStatus(id string, status models.AnalysisStatus) error {
	query := `
		UPDATE code_analyses
		SET status = $1, updated_at = $2
		WHERE id = $3
	`

	_, err := s.db.Exec(query, status, time.Now(), id)
	return err
}

func (s *CodeAnalysisService) saveResults(id string, results *models.AnalysisResult) error {
	resultsJSON, err := json.Marshal(results)
	if err != nil {
		return fmt.Errorf("failed to marshal results: %w", err)
	}

	query := `
		UPDATE code_analyses
		SET results = $1, updated_at = $2
		WHERE id = $3
	`

	_, err = s.db.Exec(query, string(resultsJSON), time.Now(), id)
	return err
}

func (s *CodeAnalysisService) GetResults(id string) (*models.AnalysisResult, error) {
	analysis, err := s.GetAnalysis(id)
	if err != nil {
		return nil, err
	}

	if analysis.Results == nil {
		return nil, fmt.Errorf("analysis results not found")
	}

	return analysis.Results, nil
}

func (s *CodeAnalysisService) DeleteAnalysis(id string) error {
	query := "DELETE FROM code_analyses WHERE id = $1"

	result, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete analysis: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("analysis not found")
	}

	// Publish deletion event
	event := map[string]interface{}{
		"analysis_id": id,
		"deleted_at":  time.Now(),
	}

	err = s.producer.PublishCodeAnalysisEvent(context.Background(), id, "analysis_deleted", event)
	if err != nil {
		logrus.Errorf("Failed to publish analysis deleted event: %v", err)
	}

	return nil
}
