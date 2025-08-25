package services

import (
	"backend-service/dto"
	"context"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestGetCountryRevenue_WithoutFilter_Success tests successful country revenue retrieval without filter
func TestGetCountryRevenue_WithoutFilter_Success(t *testing.T) {
	// ARRANGE
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	// Create GORM DB with mock
	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()

	page, limit := 1, 10
	country := ""
	totalCount := int64(5)

	// Mock the count query
	countQuery := regexp.QuoteMeta("SELECT COUNT(*) FROM dashboard_country_revenue")
	mock.ExpectQuery(countQuery).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(totalCount))

	// Mock the data query (Postgres uses $1, $2 placeholders)
	dataQuery := regexp.QuoteMeta("SELECT * FROM dashboard_country_revenue ORDER BY revenue_rank LIMIT $1 OFFSET $2")
	rows := sqlmock.NewRows([]string{
		"country", "product_name", "total_revenue", "transaction_count",
		"total_quantity", "avg_price", "revenue_rank",
	}).AddRow("USA", "iPhone", 50000.0, 1000, 2000, 999.99, 1).
		AddRow("Canada", "MacBook", 25000.0, 500, 1000, 1999.99, 2)

	mock.ExpectQuery(dataQuery).
		WithArgs(limit, 0).
		WillReturnRows(rows)

	// ACT
	result, err := service.GetCountryRevenue(ctx, page, limit, country)

	// ASSERT
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, page, result.Page)
	assert.Equal(t, limit, result.Limit)
	assert.Equal(t, totalCount, result.TotalCount)
	assert.False(t, result.HasMore) // 1*10 >= 5

	// Verify data structure
	resultData := result.Data.([]dto.CountryRevenueResponse)
	assert.Len(t, resultData, 2)
	assert.Equal(t, "USA", resultData[0].Country)
	assert.Equal(t, "iPhone", resultData[0].ProductName)
	assert.Equal(t, 50000.0, resultData[0].TotalRevenue)

	// Verify all expectations were met
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetCountryRevenue_WithCountryFilter_Success tests country revenue with country filter
func TestGetCountryRevenue_WithCountryFilter_Success(t *testing.T) {
	// ARRANGE
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()

	page, limit := 1, 5
	country := "USA"
	totalCount := int64(1)

	// Mock count query with WHERE clause
	// Mock count query with WHERE clause (Postgres uses $1 not ?)
	countQuery := regexp.QuoteMeta("SELECT COUNT(*) FROM dashboard_country_revenue WHERE LOWER(country) = LOWER($1)")
	mock.ExpectQuery(countQuery).
		WithArgs(country).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(totalCount))

	// Mock data query with WHERE clause (Postgres uses $1, $2, $3)
	dataQuery := regexp.QuoteMeta("SELECT * FROM dashboard_country_revenue WHERE LOWER(country) = LOWER($1) ORDER BY revenue_rank LIMIT $2 OFFSET $3")
	rows := sqlmock.NewRows([]string{
		"country", "product_name", "total_revenue", "transaction_count",
		"total_quantity", "avg_price", "revenue_rank",
	}).AddRow("USA", "iPhone", 50000.0, 1000, 2000, 999.99, 1)

	mock.ExpectQuery(dataQuery).
		WithArgs(country, limit, 0).
		WillReturnRows(rows)

	// ACT
	result, err := service.GetCountryRevenue(ctx, page, limit, country)

	// ASSERT
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, page, result.Page)
	assert.Equal(t, limit, result.Limit)
	assert.Equal(t, totalCount, result.TotalCount)
	assert.False(t, result.HasMore)

	resultData := result.Data.([]dto.CountryRevenueResponse)
	assert.Len(t, resultData, 1)
	assert.Equal(t, "USA", resultData[0].Country)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetCountryRevenue_Pagination tests pagination logic
func TestGetCountryRevenue_Pagination(t *testing.T) {
	// ARRANGE
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()

	page, limit := 2, 3 // Second page, 3 items per page
	country := ""
	totalCount := int64(10)
	expectedOffset := (page - 1) * limit // = 3

	// ✅ Must match GORM's generated COUNT(*)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM dashboard_country_revenue`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(totalCount))

	// Mock data query - must match Postgres placeholders ($1, $2) and unquoted table
	rows := sqlmock.NewRows([]string{
		"country", "product_name", "total_revenue",
		"transaction_count", "total_quantity", "avg_price", "revenue_rank",
	}).AddRow("Country1", "Product1", 1000.0, 10, 20, 50.0, 4).
		AddRow("Country2", "Product2", 900.0, 9, 18, 50.0, 5).
		AddRow("Country3", "Product3", 800.0, 8, 16, 50.0, 6)

	mock.ExpectQuery(regexp.QuoteMeta(
		`SELECT * FROM dashboard_country_revenue ORDER BY revenue_rank LIMIT $1 OFFSET $2`,
	)).
		WithArgs(limit, expectedOffset).
		WillReturnRows(rows)

	// ACT
	result, err := service.GetCountryRevenue(ctx, page, limit, country)

	// ASSERT
	assert.NoError(t, err)
	assert.Equal(t, page, result.Page)
	assert.Equal(t, limit, result.Limit)
	assert.Equal(t, totalCount, result.TotalCount)
	assert.True(t, result.HasMore) // because (page * limit) = 6 < totalCount(10)

	resultData, ok := result.Data.([]dto.CountryRevenueResponse)
	assert.True(t, ok)
	assert.Len(t, resultData, 3)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetCountryRevenue_EmptyResult tests empty result handling
func TestGetCountryRevenue_EmptyResult(t *testing.T) {
	// ARRANGE
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()

	page, limit := 1, 10
	country := "NONEXISTENT"
	totalCount := int64(0)

	// ✅ Mock count query (use $1 instead of ?)
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT COUNT(*) FROM dashboard_country_revenue WHERE LOWER(country) = LOWER($1)",
	)).
		WithArgs(country).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(totalCount))

	// ✅ Mock data query (use $1, $2, $3 instead of ?)
	emptyRows := sqlmock.NewRows([]string{
		"country", "product_name", "total_revenue", "transaction_count",
		"total_quantity", "avg_price", "revenue_rank",
	})
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM dashboard_country_revenue WHERE LOWER(country) = LOWER($1) ORDER BY revenue_rank LIMIT $2 OFFSET $3",
	)).
		WithArgs(country, limit, 0).
		WillReturnRows(emptyRows)

	// ACT
	result, err := service.GetCountryRevenue(ctx, page, limit, country)

	// ASSERT
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(0), result.TotalCount)
	assert.False(t, result.HasMore)

	resultData, ok := result.Data.([]dto.CountryRevenueResponse)
	assert.True(t, ok)
	assert.Len(t, resultData, 0)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetCountryRevenue_DatabaseError tests database error handling
func TestGetCountryRevenue_DatabaseError(t *testing.T) {
	// ARRANGE
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()

	page, limit := 1, 10
	country := ""

	// Mock count query to return error
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM dashboard_country_revenue")).
		WillReturnError(fmt.Errorf("database connection failed"))

	// ACT
	result, err := service.GetCountryRevenue(ctx, page, limit, country)

	// ASSERT
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to get total count")
	assert.Contains(t, err.Error(), "database connection failed")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetCountryRevenue_ContextCancellation tests context cancellation
func TestGetCountryRevenue_ContextCancellation(t *testing.T) {
	// ARRANGE
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)

	// Create cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	page, limit := 1, 10
	country := ""

	// Mock query that should return context canceled error
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM dashboard_country_revenue")).
		WillReturnError(context.Canceled)

	// ACT
	result, err := service.GetCountryRevenue(ctx, page, limit, country)

	// ASSERT
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to get total count")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetCountryRevenue_HasMoreCalculation tests HasMore flag calculation
func TestGetCountryRevenue_HasMoreCalculation(t *testing.T) {
	testCases := []struct {
		name            string
		page            int
		limit           int
		totalCount      int64
		expectedHasMore bool
	}{
		{"First page with more data", 1, 5, 20, true},
		{"Last page exact", 4, 5, 20, false},
		{"Last page partial", 3, 10, 25, false},
		{"Single page", 1, 100, 50, false},
		{"Empty result", 1, 10, 0, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// ARRANGE
			sqlDB, mock, err := sqlmock.New()
			assert.NoError(t, err)
			defer sqlDB.Close()

			gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
				Logger: logger.Default.LogMode(logger.Silent),
			})
			assert.NoError(t, err)

			service := NewDashboardService(gormDB)
			ctx := context.Background()

			// ✅ Fix count query
			mock.ExpectQuery(regexp.QuoteMeta(
				"SELECT COUNT(*) FROM dashboard_country_revenue",
			)).
				WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(tc.totalCount))

			// Mock data query
			rows := sqlmock.NewRows([]string{
				"country", "product_name", "total_revenue", "transaction_count",
				"total_quantity", "avg_price", "revenue_rank",
			})

			// Add dummy data based on expected results
			expectedResults := int(tc.totalCount) - (tc.page-1)*tc.limit
			if expectedResults > tc.limit {
				expectedResults = tc.limit
			}
			if expectedResults < 0 {
				expectedResults = 0
			}
			for i := 0; i < expectedResults; i++ {
				rows.AddRow("Country", "Product", 1000.0, 10, 20, 50.0, i+1)
			}

			// ✅ Fix data query (Postgres placeholders)
			mock.ExpectQuery(regexp.QuoteMeta(
				"SELECT * FROM dashboard_country_revenue ORDER BY revenue_rank LIMIT $1 OFFSET $2",
			)).
				WithArgs(tc.limit, (tc.page-1)*tc.limit).
				WillReturnRows(rows)

			// ACT
			result, err := service.GetCountryRevenue(ctx, tc.page, tc.limit, "")

			// ASSERT
			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tc.expectedHasMore, result.HasMore, "HasMore calculation failed")
			assert.Equal(t, tc.totalCount, result.TotalCount)

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestGetTopProducts_Success tests fetching top products without category filter
func TestGetTopProducts_Success(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()
	limit := 2

	// Mock query without category filter
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM dashboard_top_products ORDER BY popularity_rank LIMIT $1",
	)).WithArgs(limit).WillReturnRows(sqlmock.NewRows([]string{
		"product_name", "product_id", "category", "total_purchased",
		"transaction_count", "total_revenue", "avg_price", "current_stock",
		"first_added", "last_purchased", "popularity_rank",
	}).AddRow(
		"iPhone", "P1", "Electronics", 100, 50, 50000.0, 999.99, 200,
		time.Now().AddDate(-1, 0, 0), time.Now(), 1,
	).AddRow(
		"MacBook", "P2", "Electronics", 50, 25, 25000.0, 1999.99, 50,
		time.Now().AddDate(-2, 0, 0), time.Now(), 2,
	))

	result, err := service.GetTopProducts(ctx, limit, "")

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "iPhone", result[0].ProductName)
	assert.Equal(t, "MacBook", result[1].ProductName)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetTopProducts_WithCategory tests fetching top products with a category filter
func TestGetTopProducts_WithCategory(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()
	limit := 1
	category := "Electronics"

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM dashboard_top_products WHERE LOWER(category) = LOWER($1) ORDER BY popularity_rank LIMIT $2",
	)).WithArgs(category, limit).WillReturnRows(sqlmock.NewRows([]string{
		"product_name", "product_id", "category", "total_purchased",
		"transaction_count", "total_revenue", "avg_price", "current_stock",
		"first_added", "last_purchased", "popularity_rank",
	}).AddRow(
		"iPhone", "P1", "Electronics", 100, 50, 50000.0, 999.99, 200,
		time.Now().AddDate(-1, 0, 0), time.Now(), 1,
	))

	result, err := service.GetTopProducts(ctx, limit, category)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "iPhone", result[0].ProductName)
	assert.Equal(t, "Electronics", result[0].Category)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetTopProducts_DatabaseError tests database error scenario
func TestGetTopProducts_DatabaseError(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()
	limit := 2

	// Mock query to return error
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM dashboard_top_products ORDER BY popularity_rank LIMIT $1",
	)).WithArgs(limit).WillReturnError(fmt.Errorf("database connection failed"))

	result, err := service.GetTopProducts(ctx, limit, "")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to fetch top products")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetMonthlySales_Success tests fetching monthly sales without year filter
func TestGetMonthlySales_Success(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()

	// Mock query without year filter
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM dashboard_monthly_sales ORDER BY sort_date DESC",
	)).WillReturnRows(sqlmock.NewRows([]string{
		"month", "total_sales", "total_volume", "transaction_count",
		"unique_customers", "unique_products", "avg_transaction_value",
	}).AddRow(
		"2025-01", 100000.0, 1000, 500, 400, 50, 200.0,
	).AddRow(
		"2024-12", 80000.0, 800, 400, 350, 45, 200.0,
	))

	result, err := service.GetMonthlySales(ctx, "")

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "2025-01", result[0].Month)
	assert.Equal(t, "2024-12", result[1].Month)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetMonthlySales_WithYearFilter tests fetching monthly sales filtered by year
func TestGetMonthlySales_WithYearFilter(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()
	yearFilter := "2025"

	// Mock query with year filter
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM dashboard_monthly_sales WHERE month LIKE $1 ORDER BY sort_date DESC",
	)).WithArgs(yearFilter + "%").WillReturnRows(sqlmock.NewRows([]string{
		"month", "total_sales", "total_volume", "transaction_count",
		"unique_customers", "unique_products", "avg_transaction_value",
	}).AddRow(
		"2025-01", 100000.0, 1000, 500, 400, 50, 200.0,
	))

	result, err := service.GetMonthlySales(ctx, yearFilter)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "2025-01", result[0].Month)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetMonthlySales_DatabaseError tests database error scenario
func TestGetMonthlySales_DatabaseError(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()

	// Mock query to return error
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM dashboard_monthly_sales ORDER BY sort_date DESC",
	)).WillReturnError(fmt.Errorf("database connection failed"))

	result, err := service.GetMonthlySales(ctx, "")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to fetch monthly sales")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTopRegions_Success(t *testing.T) {
	// ARRANGE
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()

	limit := 2
	country := ""

	rows := sqlmock.NewRows([]string{
		"region", "country", "total_revenue", "items_sold", "transaction_count",
		"unique_customers", "unique_products", "avg_transaction_value", "revenue_rank",
	}).AddRow("Region1", "USA", 50000.0, 100, 50, 40, 20, 1000.0, 1).
		AddRow("Region2", "Canada", 30000.0, 60, 30, 20, 10, 1000.0, 2)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM dashboard_top_regions ORDER BY revenue_rank LIMIT $1",
	)).WithArgs(limit).WillReturnRows(rows)

	// ACT
	result, err := service.GetTopRegions(ctx, limit, country)

	// ASSERT
	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Region1", result[0].Region)
	assert.Equal(t, "USA", result[0].Country)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTopRegions_WithCountryFilter_Success(t *testing.T) {
	// ARRANGE
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()

	limit := 1
	country := "USA"

	rows := sqlmock.NewRows([]string{
		"region", "country", "total_revenue", "items_sold", "transaction_count",
		"unique_customers", "unique_products", "avg_transaction_value", "revenue_rank",
	}).AddRow("Region1", "USA", 50000.0, 100, 50, 40, 20, 1000.0, 1)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM dashboard_top_regions WHERE LOWER(country) = LOWER($1) ORDER BY revenue_rank LIMIT $2",
	)).WithArgs(country, limit).WillReturnRows(rows)

	// ACT
	result, err := service.GetTopRegions(ctx, limit, country)

	// ASSERT
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "USA", result[0].Country)
	assert.Equal(t, "Region1", result[0].Region)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetTopRegions_DatabaseError(t *testing.T) {
	// ARRANGE
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer sqlDB.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	service := NewDashboardService(gormDB)
	ctx := context.Background()

	limit := 1
	country := ""

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM dashboard_top_regions ORDER BY revenue_rank LIMIT $1",
	)).WithArgs(limit).WillReturnError(fmt.Errorf("database connection failed"))

	// ACT
	result, err := service.GetTopRegions(ctx, limit, country)

	// ASSERT
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to fetch top regions")

	assert.NoError(t, mock.ExpectationsWereMet())
}
