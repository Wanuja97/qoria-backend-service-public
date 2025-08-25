// routes/etl.routes.go
package routes

import (
	"backend-service/controllers"

	"github.com/gin-gonic/gin"
)

// ETLRouteController handles ETL route registration
type ETLRouteController struct {
	etlController controllers.ETLController
}

// NewETLRouteController creates a new ETL route controller
func NewETLRouteController(etlController controllers.ETLController) ETLRouteController {
	return ETLRouteController{etlController}
}

// RegisterETLRoutes registers all ETL-related routes
func (erc *ETLRouteController) RegisterETLRoutes(rg *gin.RouterGroup) {
	// Create ETL route group
	etlRouter := rg.Group("etl")

	// ETL Status and Control Routes
	etlRouter.GET("/status", erc.etlController.GetETLStatus) // GET /api/v1/etl/status
	etlRouter.POST("/trigger", erc.etlController.TriggerETL) // POST /api/v1/etl/trigger
	// etlRouter.GET("/jobs", erc.etlController.GetETLJobs)     // GET /api/v1/etl/jobs
	// etlRouter.GET("/metrics", erc.etlController.GetETLMetrics) // GET /api/v1/etl/metrics

	// Future enhancement routes
	// etlRouter.PUT("/schedule", erc.etlController.UpdateETLSchedule) // PUT /api/v1/etl/schedule
}
