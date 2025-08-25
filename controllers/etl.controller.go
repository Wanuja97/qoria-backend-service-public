// controllers/etl.controller.go
package controllers

import (
	"net/http"
	"time"

	"backend-service/configs"
	"backend-service/dto"
	"backend-service/logger"
	"backend-service/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ETLController handles ETL-related HTTP requests
type ETLController struct {
	DB               *gorm.DB
	Config           *configs.Config
	SchedulerService *services.SchedulerService
	ETLService       *services.ETLService
}

// NewETLController creates a new ETL controller instance
func NewETLController(DB *gorm.DB, config *configs.Config, schedulerService *services.SchedulerService) ETLController {
	etlService := services.NewETLService(DB, config)

	return ETLController{
		DB:               DB,
		Config:           config,
		SchedulerService: schedulerService,
		ETLService:       etlService,
	}
}

// GetETLStatus returns the current ETL scheduler and job status
func (ec *ETLController) GetETLStatus(ctx *gin.Context) {
	logger.Logger.Debug("ETL status endpoint accessed")

	if ec.SchedulerService == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "ETL scheduler not initialized",
		})
		return
	}

	// Get scheduler status
	schedulerStatus := ec.SchedulerService.GetStatus()

	// Get current job status
	currentJob := ec.ETLService.GetCurrentJobStatus()

	// Get recent job history
	jobHistory := ec.ETLService.GetJobHistory(5) // Last 5 jobs

	response := gin.H{
		"status": "success",
		"data": gin.H{
			"scheduler":     schedulerStatus,
			"current_job":   currentJob,
			"job_history":   jobHistory,
			"csv_directory": "./etl/csv",
		},
	}

	ctx.JSON(http.StatusOK, response)
	logger.Logger.Debug("ETL status retrieved successfully")
}

// TriggerETL manually triggers the ETL process
func (ec *ETLController) TriggerETL(ctx *gin.Context) {
	logger.Logger.Info("Manual ETL trigger requested")

	if ec.SchedulerService == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "ETL scheduler not initialized",
		})
		return
	}

	// Check if ETL is already running
	if currentJob := ec.ETLService.GetCurrentJobStatus(); currentJob != nil && currentJob.Status == "running" {
		ctx.JSON(http.StatusConflict, gin.H{
			"status":  "error",
			"message": "ETL job is already running",
			"data": gin.H{
				"current_job": currentJob,
			},
		})
		return
	}

	// Trigger manual ETL execution
	result, err := ec.SchedulerService.ManualTrigger()
	if err != nil {
		logger.Logger.WithError(err).Error("Manual ETL trigger failed")
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "ETL execution failed",
			"error":   err.Error(),
		})
		return
	}

	logger.Logger.WithFields(map[string]interface{}{
		"total_files":      result.TotalFiles,
		"successful_files": result.SuccessfulFiles,
		"failed_files":     result.FailedFiles,
		"duration":         result.Duration,
	}).Info("Manual ETL trigger completed successfully")

	ctx.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "ETL execution completed",
		"data":    result,
	})
}

// calculateMetrics calculates performance metrics from job history
func (ec *ETLController) calculateMetrics(jobHistory []*dto.ETLJobResult) map[string]interface{} {
	if len(jobHistory) == 0 {
		return nil
	}

	var (
		totalJobs                    = len(jobHistory)
		successfulJobs               = 0
		totalRows      int64         = 0
		successfulRows int64         = 0
		totalDuration  time.Duration = 0
		avgThroughput  float64       = 0
	)

	for _, job := range jobHistory {
		if job.Success {
			successfulJobs++
		}
		totalRows += job.TotalRows
		successfulRows += job.SuccessfulRows
		totalDuration += job.Duration

		if job.PerformanceMetrics != nil {
			avgThroughput += job.PerformanceMetrics.ThroughputRowsPerSecond
		}
	}

	successRate := float64(successfulJobs) / float64(totalJobs) * 100
	avgDuration := totalDuration / time.Duration(totalJobs)
	if totalJobs > 0 {
		avgThroughput = avgThroughput / float64(totalJobs)
	}

	return map[string]interface{}{
		"total_jobs":        totalJobs,
		"successful_jobs":   successfulJobs,
		"success_rate":      successRate,
		"total_rows":        totalRows,
		"successful_rows":   successfulRows,
		"avg_duration":      avgDuration.String(),
		"avg_throughput":    avgThroughput,
		"data_quality_rate": float64(successfulRows) / float64(totalRows) * 100,
	}
}
