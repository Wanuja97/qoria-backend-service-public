package controllers

import (
	"backend-service/configs"
	"backend-service/logger"
	"backend-service/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DashboardController struct {
	DB      *gorm.DB
	Service *services.DashboardService
}

func NewDashboardController(DB *gorm.DB, config *configs.Config) DashboardController {
	return DashboardController{
		DB:      DB,
		Service: services.NewDashboardService(DB),
	}
}

// ✅ 1. Country Revenue
func (dc *DashboardController) CountryRevenue(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "50"))
	country := ctx.DefaultQuery("country", "")

	result, err := dc.Service.GetCountryRevenue(ctx, page, limit, country)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// ✅ 2. Top Products
func (dc *DashboardController) TopProducts(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	category := ctx.DefaultQuery("category", "")

	result, err := dc.Service.GetTopProducts(ctx, limit, category)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// ✅ 3. Monthly Sales
func (dc *DashboardController) MonthlySales(ctx *gin.Context) {
	year := ctx.DefaultQuery("year", "")

	result, err := dc.Service.GetMonthlySales(ctx, year)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// ✅ 4. Top Regions
func (dc *DashboardController) TopRegions(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "30"))
	country := ctx.DefaultQuery("country", "")

	result, err := dc.Service.GetTopRegions(ctx, limit, country)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// ✅ 5. Summary Stats
func (dc *DashboardController) Summary(ctx *gin.Context) {
	result, err := dc.Service.GetSummaryStats(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// ✅ 6. Dashboard Overview (batch call)
func (dc *DashboardController) Overview(ctx *gin.Context) {
	result, err := dc.Service.GetDashboardOverview(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

// GetUniqueCountries handles GET /api/v1/dashboard/filters/countries
func (dc *DashboardController) GetUniqueCountries(ctx *gin.Context) {
	logger.Logger.Debug("Fetching unique countries for dropdown filters")

	countries, err := dc.Service.GetUniqueCountries(ctx.Request.Context())
	if err != nil {
		logger.Logger.WithError(err).Error("Failed to fetch unique countries")
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to fetch countries",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   countries,
		"count":  len(countries),
	})
}

// GetUniqueCategories handles GET /api/v1/dashboard/filters/categories
func (dc *DashboardController) GetUniqueCategories(ctx *gin.Context) {
	logger.Logger.Debug("Fetching unique categories for dropdown filters")

	categories, err := dc.Service.GetUniqueCategories(ctx.Request.Context())
	if err != nil {
		logger.Logger.WithError(err).Error("Failed to fetch unique categories")
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to fetch categories",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   categories,
		"count":  len(categories),
	})
}

// GetDateRanges handles GET /api/v1/dashboard/filters/date-ranges
func (dc *DashboardController) GetDateRanges(ctx *gin.Context) {
	logger.Logger.Debug("Fetching date-ranges for dropdown filters")

	dateRanges, err := dc.Service.GetDateRanges(ctx.Request.Context())
	if err != nil {
		logger.Logger.WithError(err).Error("Failed to fetch date-ranges")
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to fetch categories",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   dateRanges,
	})
}
