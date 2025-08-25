package services

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"backend-service/configs"
	"backend-service/database"
	"backend-service/dto"
	"backend-service/logger"
	"backend-service/models"

	"gorm.io/gorm"
)

// ETLService handles the core ETL pipeline operations
type ETLService struct {
	Config *configs.Config
	DB     *gorm.DB
	// ValidationService *ValidationService
	MaterializedViewMgr *database.MaterializedViewManager // Add this
	mu                  sync.RWMutex
	currentJob          *dto.ETLJobStatus
	jobHistory          []*dto.ETLJobResult
}

// NewETLService creates a new ETL service instance
func NewETLService(DB *gorm.DB, config *configs.Config) *ETLService {
	logger.Logger.Info("Initializing ETL Service")

	// validationService := NewValidationService()

	etl := &ETLService{
		Config: config,
		DB:     DB,
		// ValidationService: validationService,
		MaterializedViewMgr: database.NewMaterializedViewManager(DB), // Initialize here
		jobHistory:          make([]*dto.ETLJobResult, 0),
	}

	logger.Logger.Info("ETL Service initialized successfully")
	return etl
}

// ProcessCSVFile processes a single CSV file through the complete ETL pipeline
func (etl *ETLService) ProcessCSVFile(csvFilePath string) (*dto.ETLJobResult, error) {
	jobID := fmt.Sprintf("etl_%d", time.Now().Unix())
	startTime := time.Now()

	logger.Logger.WithFields(map[string]interface{}{
		"job_id": jobID,
		"file":   csvFilePath,
	}).Info("🚀 Starting ETL job")

	// Initialize job status
	etl.mu.Lock()
	etl.currentJob = &dto.ETLJobStatus{
		JobID:        jobID,
		Status:       "running",
		StartTime:    startTime,
		CurrentPhase: "validation",
		CurrentFile:  csvFilePath,
		LastUpdate:   startTime,
	}
	etl.mu.Unlock()

	// Create job result
	result := &dto.ETLJobResult{
		JobID:              jobID,
		StartTime:          startTime,
		FileName:           csvFilePath,
		ValidationErrors:   make(map[string]int64),
		PerformanceMetrics: &dto.PerformanceMetrics{},
	}

	// Phase 1: File Validation
	if err := etl.validateCSVFile(csvFilePath); err != nil {
		return etl.completeJob(result, false, fmt.Sprintf("File validation failed: %v", err))
	}

	// Phase 2: Estimate total rows
	totalRows, err := etl.estimateRowCount(csvFilePath)
	if err != nil {
		return etl.completeJob(result, false, fmt.Sprintf("Failed to estimate row count: %v", err))
	}

	result.TotalRows = totalRows
	etl.updateJobStatus("extraction", 0, totalRows)

	logger.Logger.WithFields(map[string]interface{}{
		"job_id":     jobID,
		"total_rows": totalRows,
	}).Info("📊 File validation completed, starting ETL pipeline")

	// Phase 3: Process CSV in batches
	config := etl.getETLConfig()

	processedRows, successfulRows, failedRows, validationErrors, err := etl.processBatches(csvFilePath, config)
	if err != nil {
		return etl.completeJob(result, false, fmt.Sprintf("Batch processing failed: %v", err))
	}

	// Phase 4: Post-processing (update aggregates, indexes, etc.)
	etl.updateJobStatus("post-processing", processedRows, totalRows)
	if err := etl.postProcessing(); err != nil {
		logger.Logger.WithError(err).Warn("Post-processing completed with warnings")
	}

	// Complete job
	result.ProcessedRows = processedRows
	result.SuccessfulRows = successfulRows
	result.FailedRows = failedRows
	result.ValidationErrors = validationErrors
	result.PerformanceMetrics.ThroughputRowsPerSecond = float64(successfulRows) / time.Since(startTime).Seconds()

	return etl.completeJob(result, true, "ETL job completed successfully")
}

// validateCSVFile performs basic CSV file validation
func (etl *ETLService) validateCSVFile(csvFilePath string) error {
	logger.Logger.WithField("file", csvFilePath).Debug("Validating CSV file")

	// Check if file exists and is readable
	file, err := os.Open(csvFilePath)
	if err != nil {
		return fmt.Errorf("cannot open file: %w", err)
	}
	defer file.Close()

	// Check file size
	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("cannot get file info: %w", err)
	}

	fileSize := fileInfo.Size()
	fileSizeMB := float64(fileSize) / (1024 * 1024)

	logger.Logger.WithFields(map[string]interface{}{
		"file_size_mb": fileSizeMB,
		"file":         csvFilePath,
	}).Debug("File size validation")

	if fileSize == 0 {
		return fmt.Errorf("file is empty")
	}

	if fileSizeMB > 10000 { // 10 GB limit
		return fmt.Errorf("file too large: %.2f MB (max 10 GB)", fileSizeMB)
	}

	// Validate CSV structure by reading header
	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf("cannot read CSV header: %w", err)
	}

	// Expected columns based on Transaction model
	expectedColumns := []string{
		"transaction_id", "transaction_date", "user_id", "country", "region",
		"product_id", "product_name", "category", "price", "quantity",
		"total_price", "stock_quantity", "added_date",
	}

	if len(header) != len(expectedColumns) {
		return fmt.Errorf("invalid column count: expected %d, got %d", len(expectedColumns), len(header))
	}

	// Validate column names (case-insensitive)
	for i, expected := range expectedColumns {
		if strings.ToLower(strings.TrimSpace(header[i])) != expected {
			logger.Logger.WithFields(map[string]interface{}{
				"expected": expected,
				"got":      header[i],
				"position": i,
			}).Warn("Column name mismatch")
		}
	}

	logger.Logger.WithField("columns", len(header)).Debug("✅ CSV file validation passed")
	return nil
}

// estimateRowCount estimates the total number of rows in the CSV file
func (etl *ETLService) estimateRowCount(csvFilePath string) (int64, error) {
	file, err := os.Open(csvFilePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.ReuseRecord = true // Memory optimization

	// Skip header
	if _, err := reader.Read(); err != nil {
		return 0, err
	}

	var count int64
	for {
		_, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			logger.Logger.WithError(err).Warn("Error reading row during count estimation")
			continue
		}
		count++
	}

	return count, nil
}

// processBatches processes the CSV file in batches
func (etl *ETLService) processBatches(csvFilePath string, config *dto.ETLConfig) (int64, int64, int64, map[string]int64, error) {
	file, err := os.Open(csvFilePath)
	if err != nil {
		return 0, 0, 0, nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.ReuseRecord = true

	// Skip header
	if _, err := reader.Read(); err != nil {
		return 0, 0, 0, nil, err
	}

	var (
		processedRows    int64
		successfulRows   int64
		failedRows       int64
		validationErrors       = make(map[string]int64)
		batchNumber            = 1
		currentBatch           = make([]models.Transaction, 0, config.BatchSize)
		rowNumber        int64 = 1
	)

	logger.Logger.WithFields(map[string]interface{}{
		"batch_size":      config.BatchSize,
		"skip_validation": config.SkipValidation,
	}).Info("Starting batch processing")

	for {
		record, err := reader.Read()
		if err == io.EOF {
			// Process final batch
			if len(currentBatch) > 0 {
				successful, failed, valErrors := etl.processBatch(currentBatch, batchNumber)
				successfulRows += successful
				failedRows += failed
				etl.mergeValidationErrors(validationErrors, valErrors)
			}
			break
		}

		if err != nil {
			logger.Logger.WithError(err).WithField("row", rowNumber).Error("Error reading CSV row")
			failedRows++
			rowNumber++
			continue
		}

		// Parse CSV record to Transaction
		transaction, err := etl.parseCSVRecord(record, rowNumber)
		if err != nil {
			logger.Logger.WithError(err).WithField("row", rowNumber).Debug("Failed to parse CSV record")
			failedRows++
			validationErrors["parse_error"]++
			rowNumber++
			continue
		}

		// Add to current batch
		currentBatch = append(currentBatch, *transaction)
		processedRows++
		rowNumber++

		// Process batch when full
		if len(currentBatch) >= config.BatchSize {
			successful, failed, valErrors := etl.processBatch(currentBatch, batchNumber)
			successfulRows += successful
			failedRows += failed
			etl.mergeValidationErrors(validationErrors, valErrors)

			// Update progress
			etl.updateJobStatus("processing", processedRows, etl.currentJob.TotalRows)

			// Reset batch
			currentBatch = make([]models.Transaction, 0, config.BatchSize)
			batchNumber++

			// Log progress every 10 batches
			if batchNumber%10 == 0 {
				logger.Logger.WithFields(map[string]interface{}{
					"batch":        batchNumber,
					"processed":    processedRows,
					"successful":   successfulRows,
					"failed":       failedRows,
					"progress_pct": float64(processedRows) / float64(etl.currentJob.TotalRows) * 100,
				}).Info("📈 Batch processing progress")
			}
		}
	}

	return processedRows, successfulRows, failedRows, validationErrors, nil
}

// processBatch processes a single batch of transactions
func (etl *ETLService) processBatch(transactions []models.Transaction, batchNumber int) (int64, int64, map[string]int64) {
	startTime := time.Now()
	validationErrors := make(map[string]int64)

	logger.Logger.WithFields(map[string]interface{}{
		"batch":      batchNumber,
		"batch_size": len(transactions),
	}).Debug("Processing batch")

	// Validate transactions if validation is enabled
	// var validTransactions []models.Transaction
	// for _, transaction := range transactions {
	// Apply data transformations
	// etl.transformTransaction(&transaction)

	// Validate if not skipped
	// if !etl.getETLConfig().SkipValidation {
	// if errors := etl.ValidationService.ValidateTransaction(&transaction); len(errors) > 0 {
	// 	// Count validation errors
	// 	for _, err := range errors {
	// 		validationErrors[err.Field]++
	// 	}
	// 	continue
	// }
	// }

	// 	validTransactions = append(validTransactions, transaction)
	// }

	// Bulk insert valid transactions
	if len(transactions) > 0 {
		if err := etl.DB.CreateInBatches(transactions, len(transactions)).Error; err != nil {
			logger.Logger.WithError(err).WithField("batch", batchNumber).Error("Failed to insert batch")
			// Return all as failed for this batch
			return 0, int64(len(transactions)), validationErrors
		}
	}

	processingTime := time.Since(startTime)
	successfulRows := int64(len(transactions))
	failedRows := int64(len(transactions)) - successfulRows

	logger.Logger.WithFields(map[string]interface{}{
		"batch":           batchNumber,
		"successful":      successfulRows,
		"failed":          failedRows,
		"processing_time": processingTime,
	}).Debug("Batch processing completed")

	return successfulRows, failedRows, validationErrors
}

// parseCSVRecord converts CSV row to Transaction struct
func (etl *ETLService) parseCSVRecord(record []string, rowNumber int64) (*models.Transaction, error) {
	if len(record) != 13 {
		return nil, fmt.Errorf("invalid number of columns: expected 13, got %d", len(record))
	}

	// Parse dates
	transactionDate, err := time.Parse("2006-01-02", strings.TrimSpace(record[1]))
	if err != nil {
		return nil, fmt.Errorf("invalid transaction_date: %v", err)
	}

	addedDate, err := time.Parse("2006-01-02", strings.TrimSpace(record[12]))
	if err != nil {
		return nil, fmt.Errorf("invalid added_date: %v", err)
	}

	// Parse numeric fields
	price, err := strconv.ParseFloat(strings.TrimSpace(record[8]), 64)
	if err != nil {
		return nil, fmt.Errorf("invalid price: %v", err)
	}

	quantity, err := strconv.Atoi(strings.TrimSpace(record[9]))
	if err != nil {
		return nil, fmt.Errorf("invalid quantity: %v", err)
	}

	totalPrice, err := strconv.ParseFloat(strings.TrimSpace(record[10]), 64)
	if err != nil {
		return nil, fmt.Errorf("invalid total_price: %v", err)
	}

	stockQuantity, err := strconv.Atoi(strings.TrimSpace(record[11]))
	if err != nil {
		return nil, fmt.Errorf("invalid stock_quantity: %v", err)
	}

	return &models.Transaction{
		TransactionID:   strings.TrimSpace(record[0]),
		TransactionDate: transactionDate,
		UserID:          strings.TrimSpace(record[2]),
		Country:         strings.TrimSpace(record[3]),
		Region:          strings.TrimSpace(record[4]),
		ProductID:       strings.TrimSpace(record[5]),
		ProductName:     strings.TrimSpace(record[6]),
		Category:        strings.TrimSpace(record[7]),
		Price:           price,
		Quantity:        quantity,
		TotalPrice:      totalPrice,
		StockQuantity:   stockQuantity,
		AddedDate:       addedDate,
	}, nil
}

// postProcessing performs post-ETL operations
func (etl *ETLService) postProcessing() error {
	logger.Logger.Info("Starting post-processing operations")

	// Update database statistics
	if err := etl.updateDatabaseStatistics(); err != nil {
		logger.Logger.WithError(err).Warn("Failed to update database statistics")
	}

	// Refresh materialized views after ETL completion
	logger.Logger.Info("Refreshing materialized views after ETL completion")
	refreshStart := time.Now()

	if err := etl.MaterializedViewMgr.RefreshViewsAfterETL(); err != nil {
		logger.Logger.WithError(err).Error("Failed to refresh materialized views")
		// Don't fail the entire ETL process, but log the error
	} else {
		refreshDuration := time.Since(refreshStart)
		logger.Logger.WithField("duration", refreshDuration).Info("✅ Materialized views refreshed successfully")
	}

	// Update cache invalidation
	if err := etl.invalidateDashboardCache(); err != nil {
		logger.Logger.WithError(err).Warn("Failed to invalidate dashboard cache")
	}

	logger.Logger.Info("Post-processing completed")
	return nil
}

// GetCurrentJobStatus returns the current job status
func (etl *ETLService) GetCurrentJobStatus() *dto.ETLJobStatus {
	etl.mu.RLock()
	defer etl.mu.RUnlock()

	if etl.currentJob == nil {
		return nil
	}

	// Create copy to avoid race conditions
	status := *etl.currentJob
	return &status
}

// // GetJobHistory returns recent job history
func (etl *ETLService) GetJobHistory(limit int) []*dto.ETLJobResult {
	etl.mu.RLock()
	defer etl.mu.RUnlock()

	if limit <= 0 || limit > len(etl.jobHistory) {
		limit = len(etl.jobHistory)
	}

	// Return most recent jobs
	start := len(etl.jobHistory) - limit
	if start < 0 {
		start = 0
	}

	history := make([]*dto.ETLJobResult, len(etl.jobHistory[start:]))
	copy(history, etl.jobHistory[start:])

	return history
}

// Helper methods

func (etl *ETLService) getETLConfig() *dto.ETLConfig {
	return &dto.ETLConfig{
		BatchSize:      500, // 25k records per batch
		WorkerCount:    4,   // 4 concurrent workers
		ProcessTimeout: 2 * time.Hour,
		SkipValidation: false, // Enable validation
		EnableMetrics:  true,
		RetryAttempts:  3,
	}
}

func (etl *ETLService) updateJobStatus(phase string, processed, total int64) {
	etl.mu.Lock()
	defer etl.mu.Unlock()

	if etl.currentJob != nil {
		etl.currentJob.CurrentPhase = phase
		etl.currentJob.ProcessedRows = processed
		etl.currentJob.TotalRows = total
		if total > 0 {
			etl.currentJob.ProgressPercent = float64(processed) / float64(total) * 100
		}
		etl.currentJob.LastUpdate = time.Now()
	}
}

func (etl *ETLService) completeJob(result *dto.ETLJobResult, success bool, message string) (*dto.ETLJobResult, error) {
	endTime := time.Now()
	result.EndTime = endTime
	result.Duration = endTime.Sub(result.StartTime)
	result.Success = success

	if !success {
		result.ErrorMessage = message
	}

	// Update current job status
	etl.mu.Lock()
	if etl.currentJob != nil {
		if success {
			etl.currentJob.Status = "completed"
		} else {
			etl.currentJob.Status = "failed"
			etl.currentJob.Errors = append(etl.currentJob.Errors, message)
		}
	}

	// Add to job history
	etl.jobHistory = append(etl.jobHistory, result)

	// Keep only last 50 jobs in memory
	if len(etl.jobHistory) > 50 {
		etl.jobHistory = etl.jobHistory[1:]
	}

	etl.currentJob = nil // Clear current job
	etl.mu.Unlock()

	if success {
		logger.Logger.WithFields(map[string]interface{}{
			"job_id":          result.JobID,
			"duration":        result.Duration,
			"processed_rows":  result.ProcessedRows,
			"successful_rows": result.SuccessfulRows,
			"failed_rows":     result.FailedRows,
			"throughput":      result.PerformanceMetrics.ThroughputRowsPerSecond,
		}).Info("✅ ETL job completed successfully")
		return result, nil
	} else {
		logger.Logger.WithFields(map[string]interface{}{
			"job_id": result.JobID,
			"error":  message,
		}).Error("❌ ETL job failed")
		return result, fmt.Errorf(message)
	}
}

func (etl *ETLService) mergeValidationErrors(target, source map[string]int64) {
	for key, count := range source {
		target[key] += count
	}
}

// func (etl *ETLService) standardizeCountry(country string) string {
// 	countryMap := map[string]string{
// 		"US":            "USA",
// 		"United States": "USA",
// 		"UK":            "UK",
// 		"Britain":       "UK",
// 		"Deutschland":   "Germany",
// 		"DE":            "Germany",
// 	}

// 	if standard, exists := countryMap[country]; exists {
// 		return standard
// 	}
// 	return country
// }

func (etl *ETLService) updateDatabaseStatistics() error {
	// Update PostgreSQL statistics
	return etl.DB.Exec("ANALYZE transactions").Error
}

func (etl *ETLService) refreshAggregates() error {
	// Placeholder for refreshing materialized views or aggregate tables
	// This would be implemented based on your specific aggregate requirements
	logger.Logger.Debug("Refreshing aggregates (placeholder)")
	return nil
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// Add method to invalidate Redis cache after materialized view refresh
func (etl *ETLService) invalidateDashboardCache() error {
	// If you're using Redis caching alongside materialized views
	// This would clear the cache so fresh data is loaded
	logger.Logger.Info("Invalidating dashboard cache after materialized view refresh")

	// Example cache invalidation (if you have Redis setup)
	/*
		cacheKeys := []string{
			"dashboard:country_revenue:*",
			"dashboard:top_products:*",
			"dashboard:monthly_sales",
			"dashboard:top_regions:*",
			"dashboard:summary_stats",
		}

		for _, pattern := range cacheKeys {
			keys, err := redisClient.Keys(ctx, pattern).Result()
			if err == nil && len(keys) > 0 {
				redisClient.Del(ctx, keys...)
			}
		}
	*/

	return nil
}

// Add method to get materialized view statistics
func (etl *ETLService) GetMaterializedViewStats() ([]dto.ViewStats, error) {
	return etl.MaterializedViewMgr.GetViewStats()
}

// Add method to manually refresh views (useful for admin endpoints)
func (etl *ETLService) RefreshMaterializedViews() error {
	logger.Logger.Info("Manual materialized view refresh requested")
	return etl.MaterializedViewMgr.RefreshAllViews()
}
