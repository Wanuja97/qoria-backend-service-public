package dto

import (
	"time"
)

// SchedulerStatus represents the current scheduler status
type SchedulerStatus struct {
	IsRunning      bool       `json:"is_running"`
	LastExecution  *time.Time `json:"last_execution,omitempty"`
	NextExecution  *time.Time `json:"next_execution,omitempty"`
	ExecutionCount int64      `json:"execution_count"`
	FailureCount   int64      `json:"failure_count"`
	ScheduleTime   string     `json:"schedule_time"`
	CSVDirectory   string     `json:"csv_directory"`
	ProcessedFiles int64      `json:"processed_files_today"`
	FailedFiles    int64      `json:"failed_files_today"`
}

// FileProcessingResult represents the result of processing a single file
type FileProcessingResult struct {
	Filename      string        `json:"filename"`
	FilePath      string        `json:"file_path"`
	Success       bool          `json:"success"`
	ProcessedRows int64         `json:"processed_rows"`
	FailedRows    int64         `json:"failed_rows"`
	Duration      time.Duration `json:"duration"`
	Error         string        `json:"error,omitempty"`
	MovedTo       string        `json:"moved_to,omitempty"`
}

// BatchProcessingResult represents the result of processing multiple files
type BatchProcessingResult struct {
	StartTime          time.Time              `json:"start_time"`
	EndTime            time.Time              `json:"end_time"`
	Duration           time.Duration          `json:"duration"`
	TotalFiles         int                    `json:"total_files"`
	SuccessfulFiles    int                    `json:"successful_files"`
	FailedFiles        int                    `json:"failed_files"`
	TotalRowsProcessed int64                  `json:"total_rows_processed"`
	Results            []FileProcessingResult `json:"results"`
}
