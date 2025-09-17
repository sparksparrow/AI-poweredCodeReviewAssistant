package models

import (
	"time"

	"github.com/google/uuid"
)

type AnalysisStatus string

const (
	StatusPending   AnalysisStatus = "pending"
	StatusRunning   AnalysisStatus = "running"
	StatusCompleted AnalysisStatus = "completed"
	StatusFailed    AnalysisStatus = "failed"
	StatusCancelled AnalysisStatus = "cancelled"
)

type CodeAnalysis struct {
	ID            string          `json:"id" db:"id"`
	RepositoryURL string          `json:"repository_url" db:"repository_url"`
	Branch        string          `json:"branch" db:"branch"`
	Language      string          `json:"language" db:"language"`
	Status        AnalysisStatus  `json:"status" db:"status"`
	UserID        string          `json:"user_id" db:"user_id"`
	Results       *AnalysisResult `json:"results,omitempty" db:"results"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at" db:"updated_at"`
}

type AnalysisResult struct {
	Summary           string             `json:"summary"`
	Issues            []CodeIssue        `json:"issues"`
	Metrics           CodeMetrics        `json:"metrics"`
	Suggestions       []CodeSuggestion   `json:"suggestions"`
	SecurityIssues    []SecurityIssue    `json:"security_issues"`
	PerformanceIssues []PerformanceIssue `json:"performance_issues"`
	CodeQuality       CodeQuality        `json:"code_quality"`
	AnalysisTime      time.Time          `json:"analysis_time"`
}

type CodeIssue struct {
	ID          string    `json:"id"`
	File        string    `json:"file"`
	Line        int       `json:"line"`
	Column      int       `json:"column"`
	Severity    string    `json:"severity"` // low, medium, high, critical
	Category    string    `json:"category"` // bug, style, performance, security
	Message     string    `json:"message"`
	Description string    `json:"description"`
	Rule        string    `json:"rule"`
	Confidence  float64   `json:"confidence"` // 0.0 to 1.0
	CreatedAt   time.Time `json:"created_at"`
}

type CodeMetrics struct {
	LinesOfCode          int     `json:"lines_of_code"`
	CyclomaticComplexity float64 `json:"cyclomatic_complexity"`
	CodeDuplication      float64 `json:"code_duplication"`
	TestCoverage         float64 `json:"test_coverage"`
	MaintainabilityIndex float64 `json:"maintainability_index"`
	TechnicalDebt        string  `json:"technical_debt"`
}

type CodeSuggestion struct {
	ID          string `json:"id"`
	Type        string `json:"type"`     // refactor, optimization, best_practice
	Priority    string `json:"priority"` // low, medium, high
	Title       string `json:"title"`
	Description string `json:"description"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Example     string `json:"example,omitempty"`
}

type SecurityIssue struct {
	ID             string `json:"id"`
	Type           string `json:"type"`     // vulnerability, weakness, false_positive
	Severity       string `json:"severity"` // low, medium, high, critical
	File           string `json:"file"`
	Line           int    `json:"line"`
	Description    string `json:"description"`
	Recommendation string `json:"recommendation"`
	CWE            string `json:"cwe,omitempty"`
	CVSS           string `json:"cvss,omitempty"`
}

type PerformanceIssue struct {
	ID             string `json:"id"`
	Type           string `json:"type"`     // bottleneck, memory_leak, inefficient_algorithm
	Severity       string `json:"severity"` // low, medium, high
	File           string `json:"file"`
	Line           int    `json:"line"`
	Description    string `json:"description"`
	Impact         string `json:"impact"`
	Recommendation string `json:"recommendation"`
}

type CodeQuality struct {
	OverallScore    float64 `json:"overall_score"` // 0.0 to 10.0
	Readability     float64 `json:"readability"`
	Maintainability float64 `json:"maintainability"`
	Reliability     float64 `json:"reliability"`
	Security        float64 `json:"security"`
	Performance     float64 `json:"performance"`
}

type AnalysisConfig struct {
	EnableSecurityScan    bool     `json:"enable_security_scan"`
	EnablePerformanceScan bool     `json:"enable_performance_scan"`
	EnableCodeQualityScan bool     `json:"enable_code_quality_scan"`
	CustomRules           []string `json:"custom_rules"`
	ExcludePatterns       []string `json:"exclude_patterns"`
	MaxFileSize           int64    `json:"max_file_size"`
}

func NewCodeAnalysis(repositoryURL, branch, language, userID string) *CodeAnalysis {
	return &CodeAnalysis{
		ID:            uuid.New().String(),
		RepositoryURL: repositoryURL,
		Branch:        branch,
		Language:      language,
		Status:        StatusPending,
		UserID:        userID,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
}

func (a *CodeAnalysis) UpdateStatus(status AnalysisStatus) {
	a.Status = status
	a.UpdatedAt = time.Now()
}

func (a *CodeAnalysis) SetResults(results *AnalysisResult) {
	a.Results = results
	a.Status = StatusCompleted
	a.UpdatedAt = time.Now()
}

func (a *CodeAnalysis) SetFailed() {
	a.Status = StatusFailed
	a.UpdatedAt = time.Now()
}
