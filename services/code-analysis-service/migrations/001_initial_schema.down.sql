-- Code Analysis Service rollback migration
DROP INDEX IF EXISTS idx_analysis_issues_file_path;
DROP INDEX IF EXISTS idx_analysis_issues_category;
DROP INDEX IF EXISTS idx_analysis_issues_severity;
DROP INDEX IF EXISTS idx_analysis_issues_analysis_id;
DROP INDEX IF EXISTS idx_analysis_files_file_path;
DROP INDEX IF EXISTS idx_analysis_files_analysis_id;
DROP INDEX IF EXISTS idx_code_analyses_created_at;
DROP INDEX IF EXISTS idx_code_analyses_language;
DROP INDEX IF EXISTS idx_code_analyses_status;
DROP INDEX IF EXISTS idx_code_analyses_user_id;

DROP TABLE IF EXISTS analysis_issues;
DROP TABLE IF EXISTS analysis_files;
DROP TABLE IF EXISTS code_analyses;
