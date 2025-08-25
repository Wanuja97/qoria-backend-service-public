package dto

import "time"

// Dashboard response models
type CountryRevenueResponse struct {
	Country          string  `json:"country"`
	ProductName      string  `json:"product_name"`
	TotalRevenue     float64 `json:"total_revenue"`
	TransactionCount int64   `json:"transaction_count"`
	TotalQuantity    int64   `json:"total_quantity"`
	AvgPrice         float64 `json:"avg_price"`
	RevenueRank      int     `json:"revenue_rank"`
}

type TopProductResponse struct {
	ProductName      string    `json:"product_name"`
	ProductID        string    `json:"product_id"`
	Category         string    `json:"category"`
	TotalPurchased   int64     `json:"total_purchased"`
	TransactionCount int64     `json:"transaction_count"`
	TotalRevenue     float64   `json:"total_revenue"`
	AvgPrice         float64   `json:"avg_price"`
	CurrentStock     int       `json:"current_stock"`
	FirstAdded       time.Time `json:"first_added"`
	LastPurchased    time.Time `json:"last_purchased"`
	PopularityRank   int       `json:"popularity_rank"`
}

type MonthlySalesResponse struct {
	Month               string    `json:"month"`
	TotalSales          float64   `json:"total_sales"`
	TotalVolume         int64     `json:"total_volume"`
	TransactionCount    int64     `json:"transaction_count"`
	UniqueCustomers     int64     `json:"unique_customers"`
	UniqueProducts      int64     `json:"unique_products"`
	AvgTransactionValue float64   `json:"avg_transaction_value"`
	SortDate            time.Time `json:"-"` // For sorting only
}

type TopRegionResponse struct {
	Region              string  `json:"region"`
	Country             string  `json:"country"`
	TotalRevenue        float64 `json:"total_revenue"`
	ItemsSold           int64   `json:"items_sold"`
	TransactionCount    int64   `json:"transaction_count"`
	UniqueCustomers     int64   `json:"unique_customers"`
	UniqueProducts      int64   `json:"unique_products"`
	AvgTransactionValue float64 `json:"avg_transaction_value"`
	RevenueRank         int     `json:"revenue_rank"`
}

type DashboardSummaryResponse struct {
	TotalTransactions   int64     `json:"total_transactions"`
	TotalUsers          int64     `json:"total_users"`
	TotalProducts       int64     `json:"total_products"`
	TotalCountries      int64     `json:"total_countries"`
	TotalRegions        int64     `json:"total_regions"`
	GrandTotalRevenue   float64   `json:"grand_total_revenue"`
	GrandTotalQuantity  int64     `json:"grand_total_quantity"`
	AvgTransactionValue float64   `json:"avg_transaction_value"`
	EarliestTransaction time.Time `json:"earliest_transaction"`
	LatestTransaction   time.Time `json:"latest_transaction"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalCount int64       `json:"total_count,omitempty"`
	HasMore    bool        `json:"has_more"`
}

type CountryTrendResponse struct {
	Country           string  `json:"country"`
	TotalRevenue      float64 `json:"total_revenue"`
	TotalTransactions int64   `json:"total_transactions"`
	ProductDiversity  int64   `json:"product_diversity"`
	AvgPricePoint     float64 `json:"avg_price_point"`
}

type CategoryAnalysisResponse struct {
	Category           string  `json:"category"`
	ProductCount       int64   `json:"product_count"`
	TotalQuantitySold  int64   `json:"total_quantity_sold"`
	CategoryRevenue    float64 `json:"category_revenue"`
	AvgCategoryPrice   float64 `json:"avg_category_price"`
	MaxStockInCategory int     `json:"max_stock_in_category"`
}

type PerformanceMetricsResponse struct {
	CurrentRevenue    float64 `json:"current_revenue"`
	PreviousRevenue   float64 `json:"previous_revenue"`
	RevenueGrowth     float64 `json:"revenue_growth_percent"`
	CurrentVolume     int64   `json:"current_volume"`
	PreviousVolume    int64   `json:"previous_volume"`
	VolumeGrowth      float64 `json:"volume_growth_percent"`
	CurrentCustomers  int64   `json:"current_customers"`
	PreviousCustomers int64   `json:"previous_customers"`
	CustomerGrowth    float64 `json:"customer_growth_percent"`
}

type DashboardHealthResponse struct {
	Status    string                    `json:"status"` // healthy, degraded, critical
	ViewStats map[string]ViewHealthStat `json:"view_stats"`
	CheckTime time.Time                 `json:"check_time"`
}

type ViewHealthStat struct {
	RowCount   int64     `json:"row_count"`
	Status     string    `json:"status"`
	LastUpdate time.Time `json:"last_update,omitempty"`
	Error      string    `json:"error,omitempty"`
}

type DashboardOverviewResponse struct {
	Summary     *DashboardSummaryResponse `json:"summary"`
	TopProducts []TopProductResponse      `json:"top_products"`
	RecentSales []MonthlySalesResponse    `json:"recent_sales"`
	TopRegions  []TopRegionResponse       `json:"top_regions"`
	GeneratedAt time.Time                 `json:"generated_at"`
}

type GetDashboardOverviewRes struct {
	summary     *DashboardSummaryResponse
	topProducts []TopProductResponse
	recentSales []MonthlySalesResponse
	topRegions  []TopRegionResponse
	err         error
}

// Response types for filter options
type CountryOption struct {
	Country string `json:"country"`
}

type RegionOption struct {
	Region           string  `json:"region"`
	Country          string  `json:"country"`
	TransactionCount int64   `json:"transaction_count"`
	TotalRevenue     float64 `json:"total_revenue"`
}

type CategoryOption struct {
	Category string `json:"category"`
}

type DateRangeInfo struct {
	TotalYears     int   `json:"total_years"`
	AvailableYears []int `json:"available_years"`
}
