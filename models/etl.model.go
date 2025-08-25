package models

import "time"

type ETLJobLog struct {
	ID             uint          `json:"id" gorm:"primaryKey"`
	JobID          string        `json:"job_id" gorm:"uniqueIndex;not null"`
	StartTime      time.Time     `json:"start_time" gorm:"not null"`
	EndTime        time.Time     `json:"end_time"`
	Duration       time.Duration `json:"duration"`
	Success        bool          `json:"success" gorm:"default:false"`
	Message        string        `json:"message"`
	FilesProcessed int64         `json:"files_processed" gorm:"default:0"`
	FilesFailed    int64         `json:"files_failed" gorm:"default:0"`
	RowsProcessed  int64         `json:"rows_processed" gorm:"default:0"`
	ExecutionType  string        `json:"execution_type"` // "scheduled" or "manual"
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}
