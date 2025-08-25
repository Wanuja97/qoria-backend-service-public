// services/scheduler.service.go
package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"backend-service/configs"
	"backend-service/dto"
	"backend-service/logger"
	"backend-service/models"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// SchedulerService handles ETL scheduling and file management
type SchedulerService struct {
	Config         *configs.Config
	DB             *gorm.DB
	ETLService     *ETLService
	cron           *cron.Cron
	mu             sync.RWMutex
	isRunning      bool
	lastExecution  *time.Time
	nextExecution  *time.Time
	executionCount int64
	failureCount   int64
}

// NewSchedulerService creates a new scheduler service instance
func NewSchedulerService(db *gorm.DB, config *configs.Config) *SchedulerService {
	logger.Logger.Info("Initializing Scheduler Service")

	etlService := NewETLService(db, config)

	scheduler := &SchedulerService{
		Config:         config,
		DB:             db,
		ETLService:     etlService,
		cron:           cron.New(),
		isRunning:      false,
		executionCount: 0,
		failureCount:   0,
	}

	return scheduler
}

// Start initializes and starts the ETL scheduler
func (s *SchedulerService) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isRunning {
		return fmt.Errorf("scheduler is already running")
	}

	logger.Logger.Info("Starting ETL scheduler")

	// Create necessary directories
	if err := s.CreateDirectories(); err != nil {
		return fmt.Errorf("failed to create directories: %w", err)
	}

	// Schedule daily ETL job at 23:59
	scheduleExpression := "59 23 * * *" // Every day at 23:59
	entryID, err := s.cron.AddFunc(scheduleExpression, s.scheduledETLJob)
	if err != nil {
		return fmt.Errorf("failed to schedule ETL job: %w", err)
	}

	// Start the cron scheduler
	s.cron.Start()
	s.isRunning = true

	// Calculate next execution time
	entries := s.cron.Entries()
	for _, entry := range entries {
		if entry.ID == entryID {
			nextRun := entry.Next
			s.nextExecution = &nextRun
			break
		}
	}

	logger.Logger.WithFields(map[string]interface{}{
		"schedule":       scheduleExpression,
		"next_execution": s.nextExecution,
		"csv_directory":  s.getCSVDirectory(),
	}).Info("ETL scheduler started successfully")

	return nil
}

// Stop gracefully stops the scheduler
func (s *SchedulerService) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isRunning {
		return fmt.Errorf("scheduler is not running")
	}

	logger.Logger.Info("Stopping ETL scheduler")

	// Stop the cron scheduler
	ctx := s.cron.Stop()

	// Wait for running jobs to complete
	select {
	case <-ctx.Done():
		logger.Logger.Info("All scheduled jobs completed")
	case <-time.After(30 * time.Second):
		logger.Logger.Warn("Timeout waiting for jobs to complete, forcing shutdown")
	}

	s.isRunning = false
	s.nextExecution = nil

	logger.Logger.Info("ETL scheduler stopped successfully")
	return nil
}

// scheduledETLJob is the main scheduled job function
func (s *SchedulerService) scheduledETLJob() {
	logger.Logger.Info("🕐 Scheduled ETL job started")

	executionTime := time.Now()
	s.mu.Lock()
	s.lastExecution = &executionTime
	s.executionCount++
	s.mu.Unlock()

	// Process CSV directory
	result, err := s.ProcessCSVDirectory(s.getCSVDirectory())
	if err != nil {
		s.mu.Lock()
		s.failureCount++
		s.mu.Unlock()

		logger.Logger.WithError(err).Error("Scheduled ETL job failed")

		// Log to ETL job tracking table
		s.logETLExecution(executionTime, false, err.Error(), result)
		return
	}

	logger.Logger.WithFields(map[string]interface{}{
		"total_files":    result.TotalFiles,
		"successful":     result.SuccessfulFiles,
		"failed":         result.FailedFiles,
		"duration":       result.Duration,
		"rows_processed": result.TotalRowsProcessed,
	}).Info("✅ Scheduled ETL job completed successfully")

	// Log successful execution
	s.logETLExecution(executionTime, true, "Scheduled execution completed", result)
}

// ProcessCSVDirectory processes all CSV files in the specified directory
func (s *SchedulerService) ProcessCSVDirectory(csvDirectory string) (*dto.BatchProcessingResult, error) {
	logger.Logger.WithField("directory", csvDirectory).Info("Processing CSV directory")

	startTime := time.Now()
	result := &dto.BatchProcessingResult{
		StartTime: startTime,
		Results:   make([]dto.FileProcessingResult, 0),
	}

	// Find CSV files in directory
	csvFiles, err := s.findCSVFiles(csvDirectory)
	if err != nil {
		return result, fmt.Errorf("failed to find CSV files: %w", err)
	}

	result.TotalFiles = len(csvFiles)

	if len(csvFiles) == 0 {
		logger.Logger.WithField("directory", csvDirectory).Info("No CSV files found to process")
		result.EndTime = time.Now()
		result.Duration = result.EndTime.Sub(startTime)
		return result, nil
	}

	logger.Logger.WithField("file_count", len(csvFiles)).Info("Found CSV files to process")

	// Process each CSV file
	for _, csvFile := range csvFiles {
		fileResult := s.processSingleFile(csvFile)
		result.Results = append(result.Results, fileResult)

		if fileResult.Success {
			result.SuccessfulFiles++
			result.TotalRowsProcessed += fileResult.ProcessedRows
		} else {
			result.FailedFiles++
		}
	}

	// Clean up old files
	go s.cleanupOldFiles()

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(startTime)

	return result, nil
}

// processSingleFile processes a single CSV file
func (s *SchedulerService) processSingleFile(csvFilePath string) dto.FileProcessingResult {
	filename := filepath.Base(csvFilePath)
	logger.Logger.WithField("file", filename).Info("Processing CSV file")

	startTime := time.Now()
	result := dto.FileProcessingResult{
		Filename: filename,
		FilePath: csvFilePath,
		Success:  false,
	}

	// Process the file using ETL service
	etlResult, err := s.ETLService.ProcessCSVFile(csvFilePath)
	result.Duration = time.Since(startTime)

	if err != nil {
		result.Error = err.Error()
		result.Success = false

		// Move to failed directory
		failedPath := s.moveFileToFailed(csvFilePath)
		result.MovedTo = failedPath

		logger.Logger.WithFields(map[string]interface{}{
			"file":     filename,
			"error":    err.Error(),
			"duration": result.Duration,
			"moved_to": failedPath,
		}).Error("Failed to process CSV file")
	} else {
		result.Success = true
		result.ProcessedRows = etlResult.ProcessedRows
		result.FailedRows = etlResult.FailedRows

		// Move to processed directory
		processedPath := s.moveFileToProcessed(csvFilePath)
		result.MovedTo = processedPath

		logger.Logger.WithFields(map[string]interface{}{
			"file":           filename,
			"processed_rows": result.ProcessedRows,
			"failed_rows":    result.FailedRows,
			"duration":       result.Duration,
			"moved_to":       processedPath,
		}).Info("Successfully processed CSV file")
	}

	return result
}

// findCSVFiles finds all CSV files in the given directory
func (s *SchedulerService) findCSVFiles(directory string) ([]string, error) {
	var csvFiles []string

	// Check if directory exists
	if _, err := os.Stat(directory); os.IsNotExist(err) {
		return csvFiles, fmt.Errorf("directory does not exist: %s", directory)
	}

	entries, err := os.ReadDir(directory)
	if err != nil {
		return csvFiles, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue // Skip subdirectories
		}

		filename := entry.Name()
		if strings.HasSuffix(strings.ToLower(filename), ".csv") {
			fullPath := filepath.Join(directory, filename)
			csvFiles = append(csvFiles, fullPath)
		}
	}

	return csvFiles, nil
}

// moveFileToProcessed moves successfully processed file to processed directory
func (s *SchedulerService) moveFileToProcessed(csvFilePath string) string {
	filename := filepath.Base(csvFilePath)
	timestamp := time.Now().Format("20060102_150405")

	// Create new filename with timestamp
	nameWithoutExt := strings.TrimSuffix(filename, ".csv")
	newFilename := fmt.Sprintf("%s_%s_processed.csv", nameWithoutExt, timestamp)

	processedDir := filepath.Join(s.getCSVDirectory(), "processed")
	newPath := filepath.Join(processedDir, newFilename)

	if err := os.Rename(csvFilePath, newPath); err != nil {
		logger.Logger.WithError(err).WithFields(map[string]interface{}{
			"source": csvFilePath,
			"target": newPath,
		}).Error("Failed to move file to processed directory")
		return csvFilePath // Return original path if move failed
	}

	logger.Logger.WithFields(map[string]interface{}{
		"source": filename,
		"target": newFilename,
	}).Debug("File moved to processed directory")

	return newPath
}

// moveFileToFailed moves failed file to failed directory
func (s *SchedulerService) moveFileToFailed(csvFilePath string) string {
	filename := filepath.Base(csvFilePath)
	timestamp := time.Now().Format("20060102_150405")

	// Create new filename with timestamp
	nameWithoutExt := strings.TrimSuffix(filename, ".csv")
	newFilename := fmt.Sprintf("%s_%s_failed.csv", nameWithoutExt, timestamp)

	failedDir := filepath.Join(s.getCSVDirectory(), "failed")
	newPath := filepath.Join(failedDir, newFilename)

	if err := os.Rename(csvFilePath, newPath); err != nil {
		logger.Logger.WithError(err).WithFields(map[string]interface{}{
			"source": csvFilePath,
			"target": newPath,
		}).Error("Failed to move file to failed directory")
		return csvFilePath // Return original path if move failed
	}

	logger.Logger.WithFields(map[string]interface{}{
		"source": filename,
		"target": newFilename,
	}).Warn("File moved to failed directory")

	return newPath
}

// cleanupOldFiles archives old processed and failed files
func (s *SchedulerService) cleanupOldFiles() {
	logger.Logger.Debug("Starting cleanup of old files")

	cutoffTime := time.Now().AddDate(0, 0, -7) // 7 days ago

	// Cleanup processed files
	processedDir := filepath.Join(s.getCSVDirectory(), "processed")
	s.archiveOldFiles(processedDir, cutoffTime)

	// Cleanup failed files
	failedDir := filepath.Join(s.getCSVDirectory(), "failed")
	s.archiveOldFiles(failedDir, cutoffTime)

	logger.Logger.Debug("File cleanup completed")
}

// archiveOldFiles moves old files to archive directory
func (s *SchedulerService) archiveOldFiles(directory string, cutoffTime time.Time) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		logger.Logger.WithError(err).WithField("directory", directory).Error("Failed to read directory for cleanup")
		return
	}

	archiveDir := filepath.Join(s.getCSVDirectory(), "archive")
	todayDir := filepath.Join(archiveDir, time.Now().Format("2006/01/02"))

	// Create archive subdirectory
	if err := os.MkdirAll(todayDir, 0755); err != nil {
		logger.Logger.WithError(err).Error("Failed to create archive directory")
		return
	}

	archivedCount := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoffTime) {
			sourcePath := filepath.Join(directory, entry.Name())
			targetPath := filepath.Join(todayDir, entry.Name())

			if err := os.Rename(sourcePath, targetPath); err == nil {
				archivedCount++
			}
		}
	}

	if archivedCount > 0 {
		logger.Logger.WithFields(map[string]interface{}{
			"directory":      directory,
			"archived_files": archivedCount,
			"archive_dir":    todayDir,
		}).Info("Archived old files")
	}
}

// CreateDirectories creates all necessary ETL directories
func (s *SchedulerService) CreateDirectories() error {
	directories := []string{
		s.getCSVDirectory(),
		filepath.Join(s.getCSVDirectory(), "processed"),
		filepath.Join(s.getCSVDirectory(), "failed"),
		filepath.Join(s.getCSVDirectory(), "archive"),
		"./etl/logs",
		"./etl/temp/batches",
		"./etl/temp/checkpoints",
	}

	for _, dir := range directories {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
		logger.Logger.WithField("directory", dir).Debug("Directory created or verified")
	}

	logger.Logger.Info("All ETL directories created successfully")
	return nil
}

// GetStatus returns the current scheduler status
func (s *SchedulerService) GetStatus() *dto.SchedulerStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status := &dto.SchedulerStatus{
		IsRunning:      s.isRunning,
		LastExecution:  s.lastExecution,
		NextExecution:  s.nextExecution,
		ExecutionCount: s.executionCount,
		FailureCount:   s.failureCount,
		ScheduleTime:   "21:40 daily",
		CSVDirectory:   s.getCSVDirectory(),
		ProcessedFiles: s.getTodayFileCount("processed"),
		FailedFiles:    s.getTodayFileCount("failed"),
	}
	logger.Logger.WithFields(map[string]interface{}{
		"is_running":      status.IsRunning,
		"last_execution":  status.LastExecution,
		"next_execution":  status.NextExecution,
		"execution_count": status.ExecutionCount,
		"failure_count":   status.FailureCount,
		"schedule_time":   status.ScheduleTime,
		"csv_directory":   status.CSVDirectory,
		"processed_files": status.ProcessedFiles,
		"failed_files":    status.FailedFiles,
	}).Debug("Current scheduler status")
	return status
}

// ManualTrigger manually triggers ETL processing
func (s *SchedulerService) ManualTrigger() (*dto.BatchProcessingResult, error) {
	logger.Logger.Info("Manual ETL trigger initiated")

	executionTime := time.Now()
	s.mu.Lock()
	s.lastExecution = &executionTime
	s.executionCount++
	s.mu.Unlock()

	result, err := s.ProcessCSVDirectory(s.getCSVDirectory())
	if err != nil {
		s.mu.Lock()
		s.failureCount++
		s.mu.Unlock()

		// Log failed execution
		s.logETLExecution(executionTime, false, err.Error(), result)
		return result, err
	}

	// Log successful execution
	s.logETLExecution(executionTime, true, "Manual trigger completed", result)

	logger.Logger.WithFields(map[string]interface{}{
		"total_files":    result.TotalFiles,
		"successful":     result.SuccessfulFiles,
		"failed":         result.FailedFiles,
		"duration":       result.Duration,
		"rows_processed": result.TotalRowsProcessed,
	}).Info("Manual ETL trigger completed")

	return result, nil
}

// Helper methods

func (s *SchedulerService) getCSVDirectory() string {
	return "./etl/csv"
}

func (s *SchedulerService) getTodayFileCount(subdirectory string) int64 {
	dir := filepath.Join(s.getCSVDirectory(), subdirectory)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}

	today := time.Now().Format("20060102")
	count := int64(0)

	for _, entry := range entries {
		if strings.Contains(entry.Name(), today) {
			count++
		}
	}

	return count
}

// logETLExecution logs ETL execution to database for tracking
func (s *SchedulerService) logETLExecution(startTime time.Time, success bool, message string, result *dto.BatchProcessingResult) {
	// Create ETL job log entry
	jobLog := models.ETLJobLog{
		JobID:          fmt.Sprintf("etl_%d", startTime.Unix()),
		StartTime:      startTime,
		EndTime:        result.EndTime,
		Duration:       result.Duration,
		Success:        success,
		Message:        message,
		FilesProcessed: int64(result.SuccessfulFiles),
		FilesFailed:    int64(result.FailedFiles),
		RowsProcessed:  result.TotalRowsProcessed,
		ExecutionType:  "scheduled", // or "manual"
	}

	if err := s.DB.Create(&jobLog).Error; err != nil {
		logger.Logger.WithError(err).Error("Failed to log ETL execution to database")
	}
}
