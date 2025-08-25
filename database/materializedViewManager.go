package database

import (
	"fmt"
	"time"

	"backend-service/dto"
	"backend-service/logger"

	"gorm.io/gorm"
)

// MaterializedViewManager handles all materialized view operations
type MaterializedViewManager struct {
	db *gorm.DB
}

// NewMaterializedViewManager creates a new manager instance
func NewMaterializedViewManager(db *gorm.DB) *MaterializedViewManager {
	return &MaterializedViewManager{db: db}
}

// CreateAllMaterializedViews creates all dashboard materialized views
func (mv *MaterializedViewManager) CreateAllMaterializedViews() error {
	logger.Logger.Info("🎯 Creating materialized views for dashboard analytics")
	startTime := time.Now()

	views := []dto.MaterializedView{
		{
			Name: "dashboard_country_revenue",
			Query: `
				SELECT 
					country,
					product_name,
					SUM(total_price) as total_revenue,
					COUNT(*) as transaction_count,
					SUM(quantity) as total_quantity,
					AVG(price) as avg_price,
					ROW_NUMBER() OVER (ORDER BY SUM(total_price) DESC) as revenue_rank
				FROM transactions 
				GROUP BY country, product_name 
				ORDER BY total_revenue DESC
			`,
			Description: "Country-Product revenue aggregation",
			Indexes: []string{
				"CREATE INDEX IF NOT EXISTS idx_mv_country_revenue_rank ON dashboard_country_revenue(revenue_rank)",
				"CREATE INDEX IF NOT EXISTS idx_mv_country_revenue_country ON dashboard_country_revenue(country)",
				"CREATE INDEX IF NOT EXISTS idx_mv_country_revenue_product ON dashboard_country_revenue(product_name)",
			},
			RefreshTime: 30 * time.Second,
		},
		{
			Name: "dashboard_top_products",
			Query: `
				SELECT 
					product_name,
					product_id,
					category,
					SUM(quantity) as total_purchased,
					COUNT(*) as transaction_count,
					SUM(total_price) as total_revenue,
					AVG(price) as avg_price,
					MAX(stock_quantity) as current_stock,
					MIN(added_date) as first_added,
					MAX(transaction_date) as last_purchased,
					ROW_NUMBER() OVER (ORDER BY SUM(quantity) DESC) as popularity_rank
				FROM transactions 
				GROUP BY product_name, product_id, category
				ORDER BY total_purchased DESC
			`,
			Description: "Top products by purchase frequency",
			Indexes: []string{
				"CREATE INDEX IF NOT EXISTS idx_mv_top_products_rank ON dashboard_top_products(popularity_rank)",
				"CREATE INDEX IF NOT EXISTS idx_mv_top_products_category ON dashboard_top_products(category)",
			},
			RefreshTime: 20 * time.Second,
		},
		{
			Name: "dashboard_monthly_sales",
			Query: `
				SELECT 
					TO_CHAR(date_trunc('month', transaction_date), 'YYYY-MM') as month,
					date_trunc('month', transaction_date) as sort_date,
					SUM(total_price) as total_sales,
					SUM(quantity) as total_volume,
					COUNT(*) as transaction_count,
					COUNT(DISTINCT user_id) as unique_customers,
					COUNT(DISTINCT product_name) as unique_products,
					AVG(total_price) as avg_transaction_value
				FROM transactions 
				GROUP BY date_trunc('month', transaction_date)
				ORDER BY date_trunc('month', transaction_date) DESC
			`,
			Description: "Monthly sales aggregation",
			Indexes: []string{
				"CREATE INDEX IF NOT EXISTS idx_mv_monthly_sales_date ON dashboard_monthly_sales(sort_date DESC)",
				"CREATE INDEX IF NOT EXISTS idx_mv_monthly_sales_month ON dashboard_monthly_sales(month)",
			},
			RefreshTime: 10 * time.Second,
		},
		{
			Name: "dashboard_top_regions",
			Query: `
				SELECT 
					region,
					country,
					SUM(total_price) as total_revenue,
					SUM(quantity) as items_sold,
					COUNT(*) as transaction_count,
					COUNT(DISTINCT user_id) as unique_customers,
					COUNT(DISTINCT product_name) as unique_products,
					AVG(total_price) as avg_transaction_value,
					ROW_NUMBER() OVER (ORDER BY SUM(total_price) DESC) as revenue_rank
				FROM transactions 
				GROUP BY region, country
				ORDER BY total_revenue DESC
			`,
			Description: "Top regions by revenue",
			Indexes: []string{
				"CREATE INDEX IF NOT EXISTS idx_mv_top_regions_rank ON dashboard_top_regions(revenue_rank)",
				"CREATE INDEX IF NOT EXISTS idx_mv_top_regions_country ON dashboard_top_regions(country)",
			},
			RefreshTime: 25 * time.Second,
		},
		{
			Name: "dashboard_summary_stats",
			Query: `
				SELECT 
					COUNT(*) as total_transactions,
					COUNT(DISTINCT user_id) as total_users,
					COUNT(DISTINCT product_name) as total_products,
					COUNT(DISTINCT country) as total_countries,
					COUNT(DISTINCT region) as total_regions,
					SUM(total_price) as grand_total_revenue,
					SUM(quantity) as grand_total_quantity,
					AVG(total_price) as avg_transaction_value,
					MIN(transaction_date) as earliest_transaction,
					MAX(transaction_date) as latest_transaction
				FROM transactions
			`,
			Description: "Overall dashboard summary statistics",
			Indexes:     []string{},
			RefreshTime: 5 * time.Second,
		},
	}

	var successCount, failCount int

	for _, view := range views {
		logger.Logger.WithField("view", view.Name).Info("Creating materialized view")

		if err := mv.createSingleView(view); err != nil {
			logger.Logger.WithError(err).WithField("view", view.Name).Error("Failed to create materialized view")
			failCount++
		} else {
			logger.Logger.WithField("view", view.Name).Info("✅ Materialized view created successfully")
			successCount++
		}
	}

	totalDuration := time.Since(startTime)
	logger.Logger.WithFields(map[string]interface{}{
		"total_views": len(views),
		"successful":  successCount,
		"failed":      failCount,
		"duration":    totalDuration,
	}).Info("🎯 Materialized view creation completed")

	return nil
}

// createSingleView creates a single materialized view with its indexes
func (mv *MaterializedViewManager) createSingleView(view dto.MaterializedView) error {
	viewStart := time.Now()

	// Drop existing view if it exists
	dropQuery := fmt.Sprintf("DROP MATERIALIZED VIEW IF EXISTS %s", view.Name)
	if err := mv.db.Exec(dropQuery).Error; err != nil {
		return fmt.Errorf("failed to drop existing view: %w", err)
	}

	// Create materialized view
	createQuery := fmt.Sprintf("CREATE MATERIALIZED VIEW %s AS %s", view.Name, view.Query)
	if err := mv.db.Exec(createQuery).Error; err != nil {
		return fmt.Errorf("failed to create materialized view: %w", err)
	}

	// Create indexes on the materialized view
	for _, indexQuery := range view.Indexes {
		if err := mv.db.Exec(indexQuery).Error; err != nil {
			logger.Logger.WithError(err).WithField("index", indexQuery).Warn("Failed to create index on materialized view")
		}
	}

	duration := time.Since(viewStart)
	logger.Logger.WithFields(map[string]interface{}{
		"view":     view.Name,
		"duration": duration,
		"expected": view.RefreshTime,
	}).Debug("Materialized view created")

	return nil
}

// RefreshAllViews refreshes all materialized views
func (mv *MaterializedViewManager) RefreshAllViews() error {
	logger.Logger.Info("🔄 Refreshing all materialized views")
	startTime := time.Now()

	viewNames := []string{
		"dashboard_summary_stats", // Fastest first
		"dashboard_monthly_sales",
		"dashboard_top_products",
		"dashboard_top_regions",
		"dashboard_country_revenue", // Slowest last
	}

	var refreshResults []dto.ViewRefreshResult
	var totalErrors int

	for _, viewName := range viewNames {
		result := mv.refreshSingleView(viewName)
		refreshResults = append(refreshResults, result)

		if result.Error != nil {
			totalErrors++
			logger.Logger.WithError(result.Error).WithField("view", viewName).Error("Failed to refresh materialized view")
		} else {
			logger.Logger.WithFields(map[string]interface{}{
				"view":     viewName,
				"duration": result.Duration,
				"rows":     result.RowCount,
			}).Info("✅ Materialized view refreshed")
		}
	}

	totalDuration := time.Since(startTime)

	// Log summary
	logger.Logger.WithFields(map[string]interface{}{
		"total_views":    len(viewNames),
		"successful":     len(viewNames) - totalErrors,
		"failed":         totalErrors,
		"total_duration": totalDuration,
	}).Info("🎯 Materialized view refresh completed")

	// Return error if any view failed to refresh
	if totalErrors > 0 {
		return fmt.Errorf("failed to refresh %d out of %d materialized views", totalErrors, len(viewNames))
	}

	return nil
}

// refreshSingleView refreshes a single materialized view
func (mv *MaterializedViewManager) refreshSingleView(viewName string) dto.ViewRefreshResult {
	start := time.Now()
	result := dto.ViewRefreshResult{
		ViewName: viewName,
	}

	// Use CONCURRENTLY to allow queries during refresh (requires unique index)
	refreshQuery := fmt.Sprintf("REFRESH MATERIALIZED VIEW CONCURRENTLY %s", viewName)

	// Try concurrent refresh first, fall back to regular refresh if it fails
	err := mv.db.Exec(refreshQuery).Error
	if err != nil {
		logger.Logger.WithField("view", viewName).Debug("Concurrent refresh failed, trying regular refresh")
		refreshQuery = fmt.Sprintf("REFRESH MATERIALIZED VIEW %s", viewName)
		err = mv.db.Exec(refreshQuery).Error
	}

	result.Duration = time.Since(start)
	result.Error = err

	if err == nil {
		// Get row count after refresh
		var count int64
		countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s", viewName)
		mv.db.Raw(countQuery).Scan(&count)
		result.RowCount = count
	}

	return result
}

// RefreshViewsAfterETL refreshes materialized views after ETL completion
func (mv *MaterializedViewManager) RefreshViewsAfterETL() error {
	logger.Logger.Info("🚀 Refreshing materialized views after ETL completion")

	// Add small delay to ensure all transactions are committed
	time.Sleep(2 * time.Second)

	return mv.RefreshAllViews()
}

// GetViewStats returns statistics about materialized views
func (mv *MaterializedViewManager) GetViewStats() ([]dto.ViewStats, error) {
	query := `
		SELECT 
			schemaname,
			matviewname as view_name,
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||matviewname)) as size,
			pg_total_relation_size(schemaname||'.'||matviewname) as size_bytes
		FROM pg_matviews 
		WHERE schemaname = 'public' 
		AND matviewname LIKE 'dashboard_%'
		ORDER BY pg_total_relation_size(schemaname||'.'||matviewname) DESC
	`

	var stats []dto.ViewStats
	err := mv.db.Raw(query).Scan(&stats).Error
	return stats, err
}

// DropAllViews drops all dashboard materialized views (useful for cleanup)
func (mv *MaterializedViewManager) DropAllViews() error {
	logger.Logger.Warn("🗑️ Dropping all dashboard materialized views")

	viewNames := []string{
		"dashboard_country_revenue",
		"dashboard_top_products",
		"dashboard_monthly_sales",
		"dashboard_top_regions",
		"dashboard_summary_stats",
	}

	for _, viewName := range viewNames {
		dropQuery := fmt.Sprintf("DROP MATERIALIZED VIEW IF EXISTS %s CASCADE", viewName)
		if err := mv.db.Exec(dropQuery).Error; err != nil {
			logger.Logger.WithError(err).WithField("view", viewName).Error("Failed to drop materialized view")
		} else {
			logger.Logger.WithField("view", viewName).Info("Materialized view dropped")
		}
	}

	return nil
}

// ValidateViews checks if all required materialized views exist
func (mv *MaterializedViewManager) ValidateViews() error {
	requiredViews := []string{
		"dashboard_country_revenue",
		"dashboard_top_products",
		"dashboard_monthly_sales",
		"dashboard_top_regions",
		"dashboard_summary_stats",
	}

	var missingViews []string

	for _, viewName := range requiredViews {
		var count int
		query := "SELECT COUNT(*) FROM pg_matviews WHERE matviewname = ?"
		err := mv.db.Raw(query, viewName).Scan(&count).Error
		if err != nil || count == 0 {
			missingViews = append(missingViews, viewName)
		}
	}

	if len(missingViews) > 0 {
		return fmt.Errorf("missing required materialized views: %v", missingViews)
	}

	logger.Logger.Info("✅ All required materialized views are present")
	return nil
}

// Integration with ETL Service
func (mv *MaterializedViewManager) IntegrateWithETL(etlService interface{}) {
	// This would be called in your ETL postProcessing method
	logger.Logger.Info("Integrating materialized view refresh with ETL pipeline")
}

// Scheduler for periodic refresh (optional)
func (mv *MaterializedViewManager) StartPeriodicRefresh(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			logger.Logger.Info("Starting scheduled materialized view refresh")
			if err := mv.RefreshAllViews(); err != nil {
				logger.Logger.WithError(err).Error("Scheduled refresh failed")
			}
		}
	}()

	logger.Logger.WithField("interval", interval).Info("Started periodic materialized view refresh")
}
