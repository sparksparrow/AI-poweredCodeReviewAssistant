import { Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';

export interface CreateAnalysisRequest {
  repository_url: string;
  branch: string;
  language: string;
  user_id: string;
}

export interface RunAnalysisRequest {
  files?: string[];
}

export interface Analysis {
  id: string;
  repository_url: string;
  branch: string;
  language: string;
  status: string;
  user_id: string;
  created_at: string;
  updated_at: string;
  results?: AnalysisResult;
}

export interface AnalysisResult {
  summary: string;
  issues: CodeIssue[];
  metrics: CodeMetrics;
  suggestions: CodeSuggestion[];
  security_issues: SecurityIssue[];
  performance_issues: PerformanceIssue[];
  code_quality: CodeQuality;
  analysis_time: string;
}

export interface CodeIssue {
  id: string;
  file: string;
  line: number;
  column: number;
  severity: string;
  category: string;
  message: string;
  description: string;
  rule: string;
  confidence: number;
  created_at: string;
}

export interface CodeMetrics {
  lines_of_code: number;
  cyclomatic_complexity: number;
  code_duplication: number;
  test_coverage: number;
  maintainability_index: number;
  technical_debt: string;
}

export interface CodeSuggestion {
  id: string;
  type: string;
  priority: string;
  title: string;
  description: string;
  file: string;
  line: number;
  example?: string;
}

export interface SecurityIssue {
  id: string;
  type: string;
  severity: string;
  file: string;
  line: number;
  description: string;
  recommendation: string;
  cwe?: string;
  cvss?: string;
}

export interface PerformanceIssue {
  id: string;
  type: string;
  severity: string;
  file: string;
  line: number;
  description: string;
  impact: string;
  recommendation: string;
}

export interface CodeQuality {
  overall_score: number;
  readability: number;
  maintainability: number;
  reliability: number;
  security: number;
  performance: number;
}

export interface ListAnalysesResponse {
  analyses: Analysis[];
  total: number;
  page: number;
  page_size: number;
}

@Injectable({
  providedIn: 'root'
})
export class AnalysisService {
  private readonly API_URL = 'http://localhost:8080/api/v1/api/analysis';

  constructor(private http: HttpClient) {}

  createAnalysis(request: CreateAnalysisRequest): Observable<Analysis> {
    return this.http.post<Analysis>(this.API_URL, request);
  }

  getAnalysis(id: string): Observable<Analysis> {
    return this.http.get<Analysis>(`${this.API_URL}/${id}`);
  }

  listAnalyses(userId?: string, page: number = 1, pageSize: number = 10): Observable<ListAnalysesResponse> {
    let params = new HttpParams()
      .set('page', page.toString())
      .set('page_size', pageSize.toString());

    if (userId) {
      params = params.set('user_id', userId);
    }

    return this.http.get<ListAnalysesResponse>(this.API_URL, { params });
  }

  runAnalysis(id: string, request: RunAnalysisRequest = {}): Observable<{ message: string }> {
    return this.http.post<{ message: string }>(`${this.API_URL}/${id}/run`, request);
  }

  getResults(id: string): Observable<AnalysisResult> {
    return this.http.get<AnalysisResult>(`${this.API_URL}/${id}/results`);
  }

  deleteAnalysis(id: string): Observable<{ message: string }> {
    return this.http.delete<{ message: string }>(`${this.API_URL}/${id}`);
  }

  // Helper methods for analysis data
  getSeverityColor(severity: string): string {
    switch (severity.toLowerCase()) {
      case 'critical': return '#f44336';
      case 'high': return '#ff9800';
      case 'medium': return '#ffc107';
      case 'low': return '#4caf50';
      default: return '#757575';
    }
  }

  getSeverityIcon(severity: string): string {
    switch (severity.toLowerCase()) {
      case 'critical': return 'error';
      case 'high': return 'warning';
      case 'medium': return 'info';
      case 'low': return 'check_circle';
      default: return 'help';
    }
  }

  getCategoryIcon(category: string): string {
    switch (category.toLowerCase()) {
      case 'bug': return 'bug_report';
      case 'style': return 'format_paint';
      case 'performance': return 'speed';
      case 'security': return 'security';
      default: return 'code';
    }
  }

  formatConfidence(confidence: number): string {
    return `${Math.round(confidence * 100)}%`;
  }

  getQualityScoreColor(score: number): string {
    if (score >= 8) return '#4caf50';
    if (score >= 6) return '#ff9800';
    return '#f44336';
  }
}
