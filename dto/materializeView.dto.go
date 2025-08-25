package dto

import "time"

// MaterializedView represents a materialized view definition
type MaterializedView struct {
	Name        string
	Query       string
	Description string
	Indexes     []string
	RefreshTime time.Duration // Expected refresh time
}

// ViewRefreshResult represents the result of refreshing a materialized view
type ViewRefreshResult struct {
	ViewName string
	Duration time.Duration
	RowCount int64
	Error    error
}

// ViewStats represents materialized view statistics
type ViewStats struct {
	SchemaName string `json:"schema_name"`
	ViewName   string `json:"view_name"`
	Size       string `json:"size"`
	SizeBytes  int64  `json:"size_bytes"`
}
