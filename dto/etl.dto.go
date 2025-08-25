package dto

import (
	"backend-service/models"
	"time"
)

// ETLConfig holds ETL processing configuration
type ETLConfig struct {
	BatchSize      int           `json:"batch_size"`      // Records per batch
	WorkerCount    int           `json:"worker_count"`    // Concurrent workers
	ProcessTimeout time.Duration `json:"process_timeout"` // Max processing time
	SkipValidation bool          `json:"skip_validation"` // Skip data validation
	EnableMetrics  bool          `json:"enable_metrics"`  // Collect metrics
	RetryAttempts  int           `json:"retry_attempts"`  // Retry failed batches
}

// ETLJobStatus represents current job status
type ETLJobStatus struct {
	JobID           string    `json:"job_id"`
	Status          string    `json:"status"` // "running", "completed", "failed"
	StartTime       time.Time `json:"start_time"`
	CurrentPhase    string    `json:"current_phase"` // "validation", "extraction", "transformation", "loading"
	ProcessedRows   int64     `json:"processed_rows"`
	TotalRows       int64     `json:"total_rows"`
	ProgressPercent float64   `json:"progress_percent"`
	CurrentFile     string    `json:"current_file"`
	Errors          []string  `json:"errors,omitempty"`
	LastUpdate      time.Time `json:"last_update"`
}

// ETLJobResult represents completed job results
type ETLJobResult struct {
	JobID              string              `json:"job_id"`
	StartTime          time.Time           `json:"start_time"`
	EndTime            time.Time           `json:"end_time"`
	Duration           time.Duration       `json:"duration"`
	Success            bool                `json:"success"`
	FileName           string              `json:"file_name"`
	TotalRows          int64               `json:"total_rows"`
	ProcessedRows      int64               `json:"processed_rows"`
	SuccessfulRows     int64               `json:"successful_rows"`
	FailedRows         int64               `json:"failed_rows"`
	ValidationErrors   map[string]int64    `json:"validation_errors"`
	PerformanceMetrics *PerformanceMetrics `json:"performance_metrics"`
	ErrorMessage       string              `json:"error_message,omitempty"`
}

// PerformanceMetrics tracks ETL performance
type PerformanceMetrics struct {
	ThroughputRowsPerSecond float64       `json:"throughput_rows_per_second"`
	AvgBatchProcessingTime  time.Duration `json:"avg_batch_processing_time"`
	DatabaseInsertTime      time.Duration `json:"database_insert_time"`
	ValidationTime          time.Duration `json:"validation_time"`
	TransformationTime      time.Duration `json:"transformation_time"`
	MemoryUsageMB           float64       `json:"memory_usage_mb"`
}

// BatchJob represents a processing batch
type BatchJob struct {
	ID             string               `json:"id"`
	BatchNumber    int                  `json:"batch_number"`
	StartRow       int64                `json:"start_row"`
	EndRow         int64                `json:"end_row"`
	Records        []models.Transaction `json:"records"`
	Status         string               `json:"status"`
	ProcessingTime time.Duration        `json:"processing_time"`
	Errors         []string             `json:"errors"`
}
