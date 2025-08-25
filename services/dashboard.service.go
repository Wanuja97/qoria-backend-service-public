package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"backend-service/dto"
	"backend-service/logger"

	"gorm.io/gorm"
)

// DashboardService handles dashboard analytics using materialized views
type DashboardService struct {
	db *gorm.DB
}

// NewDashboardService creates a new dashboard service instance
func NewDashboardService(db *gorm.DB) *DashboardService {
	return &DashboardService{db: db}
}

// 1. Country-Level Revenue Table
func (s *DashboardService) GetCountryRevenue(ctx context.Context, page, limit int, country string) (*dto.PaginatedResponse, error) {
	// logger.Logger.Debugf("GetCountryRevenue called with page=%d, limit=%d, country=%s", page, limit, country)
	log.Println("GetCountryRevenue called with page=", page, " limit=", limit, " country=", country)
	// start := time.Now()

	// Build query with optional country filter
	baseQuery := "SELECT * FROM dashboard_country_revenue"
	countQuery := "SELECT COUNT(*) FROM dashboard_country_revenue"

	args := []interface{}{}
	if country != "" {
		baseQuery += " WHERE LOWER(country) = LOWER(?)"
		countQuery += " WHERE LOWER(country) = LOWER(?)"
		args = append(args, country)
	}

	baseQuery += " ORDER BY revenue_rank LIMIT ? OFFSET ?"
	args = append(args, limit, (page-1)*limit)

	// Get total count
	var totalCount int64
	err := s.db.Raw(countQuery, args[:len(args)-2]...).Scan(&totalCount).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}

	// Get data
	var results []dto.CountryRevenueResponse
	err = s.db.Raw(baseQuery, args...).Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch country revenue: %w", err)
	}

	// duration := time.Since(start)
	// logger.Logger.WithFields(map[string]interface{}{
	// 	"duration":     duration,
	// 	"result_count": len(results),
	// 	"total_count":  totalCount,
	// }).Debug("Country revenue query completed")

	return &dto.PaginatedResponse{
		Data:       results,
		Page:       page,
		Limit:      limit,
		TotalCount: totalCount,
		HasMore:    int64(page*limit) < totalCount,
	}, nil
}

// 2. Top 20 Frequently Purchased Products
func (s *DashboardService) GetTopProducts(ctx context.Context, limit int, category string) ([]dto.TopProductResponse, error) {
	// logger.Logger.WithFields(map[string]interface{}{
	// 	"limit":    limit,
	// 	"category": category,
	// }).Debug("Fetching top products from materialized view")

	// start := time.Now()

	// Build query with optional category filter
	query := "SELECT * FROM dashboard_top_products"
	args := []interface{}{}

	if category != "" {
		query += " WHERE LOWER(category) = LOWER(?)"
		args = append(args, category)
	}

	query += " ORDER BY popularity_rank LIMIT ?"
	args = append(args, limit)

	var results []dto.TopProductResponse
	err := s.db.Raw(query, args...).Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch top products: %w", err)
	}

	// duration := time.Since(start)
	// logger.Logger.WithFields(map[string]interface{}{
	// 	"duration":     duration,
	// 	"result_count": len(results),
	// }).Debug("Top products query completed")

	return results, nil
}

// 3. Monthly Sales Volume
func (s *DashboardService) GetMonthlySales(ctx context.Context, yearFilter string) ([]dto.MonthlySalesResponse, error) {
	// logger.Logger.WithField("year_filter", yearFilter).Debug("Fetching monthly sales from materialized view")

	// start := time.Now()

	// Build query with optional year filter
	query := "SELECT * FROM dashboard_monthly_sales"
	args := []interface{}{}

	if yearFilter != "" {
		query += " WHERE month LIKE ?"
		args = append(args, yearFilter+"%")
	}

	query += " ORDER BY sort_date DESC"

	var results []dto.MonthlySalesResponse
	err := s.db.Raw(query, args...).Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch monthly sales: %w", err)
	}

	// duration := time.Since(start)
	// logger.Logger.WithFields(map[string]interface{}{
	// 	"duration":     duration,
	// 	"result_count": len(results),
	// }).Debug("Monthly sales query completed")

	return results, nil
}

// 4. Top 30 Regions by Revenue
func (s *DashboardService) GetTopRegions(ctx context.Context, limit int, country string) ([]dto.TopRegionResponse, error) {
	// logger.Logger.WithFields(map[string]interface{}{
	// 	"limit":   limit,
	// 	"country": country,
	// }).Debug("Fetching top regions from materialized view")

	// start := time.Now()

	// Build query with optional country filter
	query := "SELECT * FROM dashboard_top_regions"
	args := []interface{}{}

	if country != "" {
		query += " WHERE LOWER(country) = LOWER(?)"
		args = append(args, country)
	}

	query += " ORDER BY revenue_rank LIMIT ?"
	args = append(args, limit)

	var results []dto.TopRegionResponse
	err := s.db.Raw(query, args...).Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch top regions: %w", err)
	}

	// duration := time.Since(start)
	// logger.Logger.WithFields(map[string]interface{}{
	// 	"duration":     duration,
	// 	"result_count": len(results),
	// }).Debug("Top regions query completed")

	return results, nil
}

// 5. Dashboard Summary Statistics
func (s *DashboardService) GetSummaryStats(ctx context.Context) (*dto.DashboardSummaryResponse, error) {
	logger.Logger.Debug("Fetching dashboard summary from materialized view")

	start := time.Now()

	query := "SELECT * FROM dashboard_summary_stats"

	var result dto.DashboardSummaryResponse
	err := s.db.Raw(query).Scan(&result).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch summary stats: %w", err)
	}

	duration := time.Since(start)
	logger.Logger.WithField("duration", duration).Debug("Summary stats query completed")

	return &result, nil
}

// Advanced Analytics Methods

// GetCountryTrends returns country performance trends
func (s *DashboardService) GetCountryTrends(ctx context.Context, limit int) ([]dto.CountryTrendResponse, error) {
	query := `
		SELECT 
			country,
			SUM(total_revenue) as total_revenue,
			SUM(transaction_count) as total_transactions,
			COUNT(DISTINCT product_name) as product_diversity,
			AVG(avg_price) as avg_price_point
		FROM dashboard_country_revenue 
		GROUP BY country 
		ORDER BY total_revenue DESC 
		LIMIT ?
	`

	var results []dto.CountryTrendResponse
	err := s.db.Raw(query, limit).Scan(&results).Error
	return results, err
}

// GetProductCategoryAnalysis returns category-wise product performance
func (s *DashboardService) GetProductCategoryAnalysis(ctx context.Context) ([]dto.CategoryAnalysisResponse, error) {
	query := `
		SELECT 
			category,
			COUNT(*) as product_count,
			SUM(total_purchased) as total_quantity_sold,
			SUM(total_revenue) as category_revenue,
			AVG(avg_price) as avg_category_price,
			MAX(current_stock) as max_stock_in_category
		FROM dashboard_top_products 
		GROUP BY category 
		ORDER BY category_revenue DESC
	`

	var results []dto.CategoryAnalysisResponse
	err := s.db.Raw(query).Scan(&results).Error
	return results, err
}

// GetPerformanceMetrics returns key performance indicators
func (s *DashboardService) GetPerformanceMetrics(ctx context.Context) (*dto.PerformanceMetricsResponse, error) {
	// Get recent month performance
	recentMonthQuery := `
		SELECT total_sales, total_volume, unique_customers 
		FROM dashboard_monthly_sales 
		ORDER BY sort_date DESC 
		LIMIT 1
	`

	// Get previous month for comparison
	previousMonthQuery := `
		SELECT total_sales, total_volume, unique_customers 
		FROM dashboard_monthly_sales 
		ORDER BY sort_date DESC 
		LIMIT 1 OFFSET 1
	`

	var recent, previous struct {
		TotalSales      float64 `json:"total_sales"`
		TotalVolume     int64   `json:"total_volume"`
		UniqueCustomers int64   `json:"unique_customers"`
	}

	err := s.db.Raw(recentMonthQuery).Scan(&recent).Error
	if err != nil {
		return nil, err
	}

	err = s.db.Raw(previousMonthQuery).Scan(&previous).Error
	if err != nil {
		// If no previous month, set to zero
		previous = struct {
			TotalSales      float64 `json:"total_sales"`
			TotalVolume     int64   `json:"total_volume"`
			UniqueCustomers int64   `json:"unique_customers"`
		}{}
	}

	// Calculate growth rates
	revenueGrowth := calculateGrowthRate(recent.TotalSales, previous.TotalSales)
	volumeGrowth := calculateGrowthRate(float64(recent.TotalVolume), float64(previous.TotalVolume))
	customerGrowth := calculateGrowthRate(float64(recent.UniqueCustomers), float64(previous.UniqueCustomers))

	return &dto.PerformanceMetricsResponse{
		CurrentRevenue:    recent.TotalSales,
		PreviousRevenue:   previous.TotalSales,
		RevenueGrowth:     revenueGrowth,
		CurrentVolume:     recent.TotalVolume,
		PreviousVolume:    previous.TotalVolume,
		VolumeGrowth:      volumeGrowth,
		CurrentCustomers:  recent.UniqueCustomers,
		PreviousCustomers: previous.UniqueCustomers,
		CustomerGrowth:    customerGrowth,
	}, nil
}

// Helper function to calculate growth rate
func calculateGrowthRate(current, previous float64) float64 {
	if previous == 0 {
		return 0
	}
	return ((current - previous) / previous) * 100
}

// GetDashboardHealth returns the health status of materialized views
func (s *DashboardService) GetDashboardHealth(ctx context.Context) (*dto.DashboardHealthResponse, error) {
	// Check if all materialized views have data
	views := []string{
		"dashboard_country_revenue",
		"dashboard_top_products",
		"dashboard_monthly_sales",
		"dashboard_top_regions",
		"dashboard_summary_stats",
	}

	health := &dto.DashboardHealthResponse{
		Status:    "healthy",
		ViewStats: make(map[string]dto.ViewHealthStat),
	}

	for _, viewName := range views {
		var count int64
		var lastUpdate time.Time

		// Get row count
		countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s", viewName)
		err := s.db.Raw(countQuery).Scan(&count).Error
		if err != nil {
			health.Status = "degraded"
			health.ViewStats[viewName] = dto.ViewHealthStat{
				RowCount: 0,
				Status:   "error",
				Error:    err.Error(),
			}
			continue
		}

		// Try to get last update time from pg_stat_user_tables
		updateQuery := `
			SELECT COALESCE(last_vacuum, last_autovacuum, '1970-01-01'::timestamp) as last_update
			FROM pg_stat_user_tables 
			WHERE relname = ?
		`
		s.db.Raw(updateQuery, viewName).Scan(&lastUpdate)

		status := "healthy"
		if count == 0 {
			status = "empty"
			health.Status = "degraded"
		}

		health.ViewStats[viewName] = dto.ViewHealthStat{
			RowCount:   count,
			Status:     status,
			LastUpdate: lastUpdate,
		}
	}

	return health, nil
}

// Batch query method for dashboard overview
func (s *DashboardService) GetDashboardOverview(ctx context.Context) (*dto.DashboardOverviewResponse, error) {
	logger.Logger.Debug("Fetching complete dashboard overview")

	start := time.Now()

	// Execute multiple queries concurrently
	type result struct {
		summary     *dto.DashboardSummaryResponse
		topProducts []dto.TopProductResponse
		recentSales []dto.MonthlySalesResponse
		topRegions  []dto.TopRegionResponse
		err         error
	}

	resultChan := make(chan result, 1)

	go func() {
		var r result

		// Get summary stats
		r.summary, r.err = s.GetSummaryStats(ctx)
		if r.err != nil {
			resultChan <- r
			return
		}

		// Get top 10 products
		r.topProducts, r.err = s.GetTopProducts(ctx, 30, "")
		if r.err != nil {
			resultChan <- r
			return
		}

		// Get last 6 months of sales
		r.recentSales, r.err = s.GetMonthlySales(ctx, "")
		if r.err != nil {
			resultChan <- r
			return
		}

		// Limit to last 6 months
		if len(r.recentSales) > 6 {
			r.recentSales = r.recentSales[:6]
		}

		// Get top 10 regions
		r.topRegions, r.err = s.GetTopRegions(ctx, 10, "")

		resultChan <- r
	}()

	// Wait for results
	r := <-resultChan
	if r.err != nil {
		return nil, fmt.Errorf("failed to fetch dashboard overview: %w", r.err)
	}

	duration := time.Since(start)
	logger.Logger.WithField("duration", duration).Debug("Dashboard overview query completed")

	return &dto.DashboardOverviewResponse{
		Summary:     r.summary,
		TopProducts: r.topProducts,
		RecentSales: r.recentSales,
		TopRegions:  r.topRegions,
		GeneratedAt: time.Now(),
	}, nil
}

// GetUniqueCountries returns all unique countries for filter dropdowns
func (s *DashboardService) GetUniqueCountries(ctx context.Context) ([]dto.CountryOption, error) {
	logger.Logger.Debug("Fetching unique countries from materialized view")

	start := time.Now()

	// Query the materialized view instead of transactions table
	query := `
		SELECT DISTINCT country
		FROM dashboard_country_revenue
		ORDER BY country
	`

	var results []dto.CountryOption
	err := s.db.Raw(query).Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch unique countries: %w", err)
	}

	duration := time.Since(start)
	logger.Logger.WithFields(map[string]interface{}{
		"duration":     duration,
		"result_count": len(results),
	}).Debug("Unique countries query from materialized view completed")

	return results, nil
}

// GetUniqueCategories returns all unique product categories
func (s *DashboardService) GetUniqueCategories(ctx context.Context) ([]dto.CategoryOption, error) {
	logger.Logger.Debug("Fetching unique categories from materialized view")

	start := time.Now()

	// Query the materialized view instead of transactions table
	query := `
		SELECT 
			category
		FROM dashboard_top_products 
		GROUP BY category 
		
	`

	var results []dto.CategoryOption
	err := s.db.Raw(query).Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch unique categories: %w", err)
	}

	duration := time.Since(start)
	logger.Logger.WithFields(map[string]interface{}{
		"duration":     duration,
		"result_count": len(results),
	}).Debug("Unique categories query from materialized view completed")

	return results, nil
}

// GetTransactionYears fetches the earliest and latest transaction and returns the available years
func (s *DashboardService) GetDateRanges(ctx context.Context) (*dto.DateRangeInfo, error) {
	type summary struct {
		EarliestTransaction time.Time `gorm:"column:earliest_transaction"`
		LatestTransaction   time.Time `gorm:"column:latest_transaction"`
	}

	var result summary

	// Fetch the summary from the materialized view
	if err := s.db.WithContext(ctx).Table("dashboard_summary_stats").Take(&result).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch summary: %w", err)
	}

	earliestYear := result.EarliestTransaction.Year()
	latestYear := result.LatestTransaction.Year()

	availableYears := make([]int, 0, latestYear-earliestYear+1)
	for y := earliestYear; y <= latestYear; y++ {
		availableYears = append(availableYears, y)
	}

	dateRange := &dto.DateRangeInfo{
		TotalYears:     latestYear - earliestYear + 1,
		AvailableYears: availableYears,
	}

	return dateRange, nil
}
