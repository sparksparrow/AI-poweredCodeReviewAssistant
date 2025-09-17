package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ai-code-review-assistant/services/code-analysis-service/internal/models"
	"github.com/sirupsen/logrus"
)

type LLMService struct {
	ollamaURL    string
	openaiAPIKey string
	httpClient   *http.Client
}

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type OllamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

type OpenAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIRequest struct {
	Model       string          `json:"model"`
	Messages    []OpenAIMessage `json:"messages"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Temperature float64         `json:"temperature,omitempty"`
}

type OpenAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func NewLLMService(ollamaURL, openaiAPIKey string) *LLMService {
	return &LLMService{
		ollamaURL:    ollamaURL,
		openaiAPIKey: openaiAPIKey,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (s *LLMService) AnalyzeCode(code string, language string) (*models.AnalysisResult, error) {
	prompt := s.buildAnalysisPrompt(code, language)

	// Try OpenAI first if API key is available
	if s.openaiAPIKey != "" {
		result, err := s.analyzeWithOpenAI(prompt)
		if err == nil {
			return result, nil
		}
		logrus.Warnf("OpenAI analysis failed, falling back to Ollama: %v", err)
	}

	// Fallback to Ollama
	result, err := s.analyzeWithOllama(prompt)
	if err != nil {
		return nil, fmt.Errorf("both OpenAI and Ollama analysis failed: %w", err)
	}

	return result, nil
}

func (s *LLMService) analyzeWithOpenAI(prompt string) (*models.AnalysisResult, error) {
	request := OpenAIRequest{
		Model: "gpt-4",
		Messages: []OpenAIMessage{
			{
				Role:    "system",
				Content: "You are an expert code reviewer. Analyze the provided code and return a detailed analysis in JSON format.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		MaxTokens:   4000,
		Temperature: 0.3,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.openaiAPIKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenAI API returned status %d", resp.StatusCode)
	}

	var openaiResp OpenAIResponse
	if err := json.NewDecoder(resp.Body).Decode(&openaiResp); err != nil {
		return nil, err
	}

	if len(openaiResp.Choices) == 0 {
		return nil, fmt.Errorf("no response from OpenAI")
	}

	content := openaiResp.Choices[0].Message.Content
	return s.parseAnalysisResponse(content)
}

func (s *LLMService) analyzeWithOllama(prompt string) (*models.AnalysisResult, error) {
	request := OllamaRequest{
		Model:  "codellama", // You can change this to any available model
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", s.ollamaURL+"/api/generate", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Ollama API returned status %d", resp.StatusCode)
	}

	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, err
	}

	return s.parseAnalysisResponse(ollamaResp.Response)
}

func (s *LLMService) buildAnalysisPrompt(code string, language string) string {
	return fmt.Sprintf(`
Please analyze the following %s code and provide a comprehensive code review in JSON format. 

Code:
%s

Please provide your analysis in the following JSON structure:
{
  "summary": "Brief summary of the analysis",
  "issues": [
    {
      "id": "unique_id",
      "file": "filename",
      "line": line_number,
      "column": column_number,
      "severity": "low|medium|high|critical",
      "category": "bug|style|performance|security",
      "message": "Brief message",
      "description": "Detailed description",
      "rule": "rule_name",
      "confidence": 0.0-1.0
    }
  ],
  "metrics": {
    "lines_of_code": number,
    "cyclomatic_complexity": number,
    "code_duplication": 0.0-1.0,
    "test_coverage": 0.0-1.0,
    "maintainability_index": 0.0-10.0,
    "technical_debt": "description"
  },
  "suggestions": [
    {
      "id": "unique_id",
      "type": "refactor|optimization|best_practice",
      "priority": "low|medium|high",
      "title": "Suggestion title",
      "description": "Detailed description",
      "file": "filename",
      "line": line_number
    }
  ],
  "security_issues": [
    {
      "id": "unique_id",
      "type": "vulnerability|weakness",
      "severity": "low|medium|high|critical",
      "file": "filename",
      "line": line_number,
      "description": "Description",
      "recommendation": "How to fix"
    }
  ],
  "performance_issues": [
    {
      "id": "unique_id",
      "type": "bottleneck|memory_leak|inefficient_algorithm",
      "severity": "low|medium|high",
      "file": "filename",
      "line": line_number,
      "description": "Description",
      "impact": "Performance impact",
      "recommendation": "How to fix"
    }
  ],
  "code_quality": {
    "overall_score": 0.0-10.0,
    "readability": 0.0-10.0,
    "maintainability": 0.0-10.0,
    "reliability": 0.0-10.0,
    "security": 0.0-10.0,
    "performance": 0.0-10.0
  }
}

Please ensure the response is valid JSON and focuses on actionable feedback.
`, language, code)
}

func (s *LLMService) parseAnalysisResponse(response string) (*models.AnalysisResult, error) {
	// Try to extract JSON from the response
	jsonStart := strings.Index(response, "{")
	jsonEnd := strings.LastIndex(response, "}")

	if jsonStart == -1 || jsonEnd == -1 || jsonStart >= jsonEnd {
		return nil, fmt.Errorf("no valid JSON found in response")
	}

	jsonStr := response[jsonStart : jsonEnd+1]

	var result models.AnalysisResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse analysis response: %w", err)
	}

	result.AnalysisTime = time.Now()
	return &result, nil
}

func (s *LLMService) GenerateCodeSuggestions(code string, language string, issueType string) ([]string, error) {
	prompt := fmt.Sprintf(`
Generate code improvement suggestions for the following %s code focusing on %s issues.

Code:
%s

Please provide 3-5 specific, actionable suggestions for improvement.
`, language, issueType, code)

	// Use the same LLM analysis but with a different prompt
	suggestions, err := s.analyzeWithOllama(prompt)
	if err != nil {
		return nil, err
	}

	var result []string
	for _, suggestion := range suggestions.Suggestions {
		result = append(result, suggestion.Description)
	}

	return result, nil
}
