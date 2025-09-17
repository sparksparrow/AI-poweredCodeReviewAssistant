package handlers

import (
	"net/http"
	"strconv"

	"github.com/ai-code-review-assistant/services/code-analysis-service/internal/models"
	"github.com/ai-code-review-assistant/services/code-analysis-service/internal/services"
	"github.com/gin-gonic/gin"
)

type AnalysisHandler struct {
	analysisService *services.CodeAnalysisService
}

type CreateAnalysisRequest struct {
	RepositoryURL string `json:"repository_url" binding:"required"`
	Branch        string `json:"branch" binding:"required"`
	Language      string `json:"language" binding:"required"`
	UserID        string `json:"user_id" binding:"required"`
}

type RunAnalysisRequest struct {
	Files []string `json:"files,omitempty"`
}

type AnalysisResponse struct {
	ID            string                 `json:"id"`
	RepositoryURL string                 `json:"repository_url"`
	Branch        string                 `json:"branch"`
	Language      string                 `json:"language"`
	Status        string                 `json:"status"`
	UserID        string                 `json:"user_id"`
	CreatedAt     string                 `json:"created_at"`
	UpdatedAt     string                 `json:"updated_at"`
	Results       *models.AnalysisResult `json:"results,omitempty"`
}

type ListAnalysesResponse struct {
	Analyses []AnalysisResponse `json:"analyses"`
	Total    int                `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

func NewAnalysisHandler(analysisService *services.CodeAnalysisService) *AnalysisHandler {
	return &AnalysisHandler{
		analysisService: analysisService,
	}
}

func (h *AnalysisHandler) CreateAnalysis(c *gin.Context) {
	var req CreateAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	analysis, err := h.analysisService.CreateAnalysis(req.RepositoryURL, req.Branch, req.Language, req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create analysis"})
		return
	}

	response := AnalysisResponse{
		ID:            analysis.ID,
		RepositoryURL: analysis.RepositoryURL,
		Branch:        analysis.Branch,
		Language:      analysis.Language,
		Status:        string(analysis.Status),
		UserID:        analysis.UserID,
		CreatedAt:     analysis.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:     analysis.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	c.JSON(http.StatusCreated, response)
}

func (h *AnalysisHandler) GetAnalysis(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Analysis ID is required"})
		return
	}

	analysis, err := h.analysisService.GetAnalysis(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Analysis not found"})
		return
	}

	response := AnalysisResponse{
		ID:            analysis.ID,
		RepositoryURL: analysis.RepositoryURL,
		Branch:        analysis.Branch,
		Language:      analysis.Language,
		Status:        string(analysis.Status),
		UserID:        analysis.UserID,
		CreatedAt:     analysis.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:     analysis.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		Results:       analysis.Results,
	}

	c.JSON(http.StatusOK, response)
}

func (h *AnalysisHandler) ListAnalyses(c *gin.Context) {
	userID := c.Query("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	analyses, total, err := h.analysisService.ListAnalyses(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list analyses"})
		return
	}

	response := ListAnalysesResponse{
		Analyses: make([]AnalysisResponse, len(analyses)),
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}

	for i, analysis := range analyses {
		response.Analyses[i] = AnalysisResponse{
			ID:            analysis.ID,
			RepositoryURL: analysis.RepositoryURL,
			Branch:        analysis.Branch,
			Language:      analysis.Language,
			Status:        string(analysis.Status),
			UserID:        analysis.UserID,
			CreatedAt:     analysis.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:     analysis.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	c.JSON(http.StatusOK, response)
}

func (h *AnalysisHandler) RunAnalysis(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Analysis ID is required"})
		return
	}

	var req RunAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.analysisService.RunAnalysis(id, req.Files)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to run analysis"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Analysis started successfully"})
}

func (h *AnalysisHandler) GetResults(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Analysis ID is required"})
		return
	}

	results, err := h.analysisService.GetResults(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Results not found"})
		return
	}

	c.JSON(http.StatusOK, results)
}

func (h *AnalysisHandler) DeleteAnalysis(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Analysis ID is required"})
		return
	}

	err := h.analysisService.DeleteAnalysis(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete analysis"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Analysis deleted successfully"})
}
