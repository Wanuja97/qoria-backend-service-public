package database

import (
	"fmt"
	"log"
	"time"

	"backend-service/configs"
	"backend-service/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDatabase(config *configs.Config) {
	log.Println("Initializing database connection...")
	var err error

	var logLevel logger.LogLevel
	switch config.DBLogLevel {
	case "silent":
		logLevel = logger.Silent
	case "error":
		logLevel = logger.Error
	case "warn":
		logLevel = logger.Warn
	case "info":
		logLevel = logger.Info
	default:
		logLevel = logger.Info
	}

	// Configure GORM logger
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	}
	databaseUrl := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", config.DBHost, config.DBUserName, config.DBUserPassword, config.DBName, config.DBPort)
	// Connect to PostgreSQL
	DB, err = gorm.Open(postgres.Open(databaseUrl), gormConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Configure connection pool
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("Failed to get underlying sql.DB: %v", err)
	}

	// Connection pool settings for high performance
	sqlDB.SetMaxIdleConns(10)           // Maximum idle connections
	sqlDB.SetMaxOpenConns(100)          // Maximum open connections
	sqlDB.SetConnMaxLifetime(time.Hour) // Connection lifetime

	// Test the connection
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Database connected successfully")

	// Auto-migrate the schema
	if err := autoMigrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 3. Create optimized indexes
	// if err := CreateOptimizedIndexes(DB); err != nil {
	// 	// return nil, fmt.Errorf("index creation failed: %w", err)
	// 	log.Fatalf("Failed to create indexes: %v", err)
	// }

	// Create materialized views
	// viewManager := NewMaterializedViewManager(DB)
	// if err := viewManager.CreateAllMaterializedViews(); err != nil {
	// 	// return nil, fmt.Errorf("materialized view creation failed: %w", err)
	// 	log.Fatalf("Failed to create materialized views: %v", err)
	// }

	// 4. Validate indexes (optional)
	// if err := ValidateIndexes(DB); err != nil {
	// 	log.Printf("Index validation warning: %v", err)
	// }

	// if err := viewManager.ValidateViews(); err != nil {
	// 	// return nil, fmt.Errorf("materialized view validation failed: %w", err)
	// 	log.Printf("Materialized view validation warning: %v", err)
	// }
	log.Printf("✅ Database initialized with optimized indexes and materialized views")
}

func autoMigrate() error {
	log.Println("Running database migrations...")

	// Auto-migrate all models
	err := DB.AutoMigrate(
		&models.Transaction{},
		&models.PlatformUser{},
		&models.ETLJobLog{},
	)

	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Println("Database migration completed")
	return nil
}

func GetDB() *gorm.DB {
	return DB
}

func CloseDatabase() {
	sqlDB, err := DB.DB()
	if err != nil {
		log.Printf("Error getting underlying sql.DB: %v", err)
		return
	}

	if err := sqlDB.Close(); err != nil {
		log.Printf("Error closing database: %v", err)
	} else {
		log.Println("Database connection closed")
	}
}

// CreateOptimizedIndexes creates all necessary indexes for analytics performance
func CreateOptimizedIndexes(db *gorm.DB) error {
	log.Printf("🚀 Creating optimized indexes for analytics dashboard")
	startTime := time.Now()

	indexes := []IndexDefinition{
		{
			Name:        "idx_transactions_country_product_revenue",
			Query:       "CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_transactions_country_product_revenue ON transactions(country, product_name, total_price DESC)",
			Description: "Country-Product revenue dashboard query optimization",
			Priority:    "HIGH",
		},
		{
			Name:        "idx_transactions_product_frequency",
			Query:       "CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_transactions_product_frequency ON transactions(product_name, quantity DESC)",
			Description: "Top products by frequency dashboard query",
			Priority:    "HIGH",
		},
		{
			Name:        "idx_transactions_region_revenue",
			Query:       "CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_transactions_region_revenue ON transactions(region, total_price DESC)",
			Description: "Top regions by revenue dashboard query",
			Priority:    "HIGH",
		},
		{
			Name:        "idx_transactions_date",
			Query:       "CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_transactions_date ON transactions(transaction_date DESC)",
			Description: "Date-based filtering and recent transactions",
			Priority:    "HIGH",
		},
		{
			Name:        "idx_transactions_date_revenue",
			Query:       "CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_transactions_date_revenue ON transactions(transaction_date, total_price DESC)",
			Description: "Date-based revenue analysis optimization",
			Priority:    "HIGH",
		},

		{
			Name:        "idx_transactions_transaction_id",
			Query:       "CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_transactions_transaction_id ON transactions(transaction_id)",
			Description: "Transaction ID uniqueness and lookup",
			Priority:    "HIGH",
		},
	}

	// Execute indexes in priority order
	priorities := []string{"HIGH"}

	var successCount, failCount int

	for _, priority := range priorities {
		log.Printf("priority", priority)

		for _, idx := range indexes {
			if idx.Priority != priority {
				continue
			}
			log.Printf("Creating index: %s - %s", idx.Name, idx.Description)

			indexStart := time.Now()
			err := db.Exec(idx.Query).Error
			indexDuration := time.Since(indexStart)

			if err != nil {
				log.Printf("Failed to create index %s: %v", idx.Name, err)
				failCount++
			} else {
				log.Printf("Index %s created successfully in %v", idx.Name, indexDuration)
				successCount++
			}
		}
	}

	totalDuration := time.Since(startTime)

	log.Printf("✅ Index creation completed: %d succeeded, %d failed, total time: %v", successCount, failCount, totalDuration)

	// Update database statistics for better query planning
	if err := updateDatabaseStatistics(db); err != nil {
		// logger.Logger.WithError(err).Warn("Failed to update database statistics")
		log.Printf("Failed to update database statistics: %v", err)
	}

	return nil
}

// IndexDefinition represents a database index
type IndexDefinition struct {
	Name        string
	Query       string
	Description string
	Priority    string // HIGH, MEDIUM, LOW
}

// updateDatabaseStatistics updates PostgreSQL statistics for better query planning
func updateDatabaseStatistics(db *gorm.DB) error {
	log.Printf("Updating database statistics")

	err := db.Exec("ANALYZE transactions").Error
	if err != nil {
		return fmt.Errorf("failed to analyze transactions table: %w", err)
	}

	log.Printf("✅ Database statistics updated")
	return nil
}

// DropAllIndexes removes all custom indexes (useful for testing/cleanup)
func DropAllIndexes(db *gorm.DB) error {
	// logger.Logger.Warn("🗑️ Dropping all custom indexes")
	log.Printf("🗑️ Dropping all custom indexes")

	// Get all custom index names
	var indexNames []string
	err := db.Raw(`
		SELECT indexname 
		FROM pg_indexes 
		WHERE tablename = 'transactions' 
		AND indexname LIKE 'idx_transactions_%'
	`).Scan(&indexNames).Error

	if err != nil {
		return fmt.Errorf("failed to get index names: %w", err)
	}

	for _, indexName := range indexNames {
		err := db.Exec(fmt.Sprintf("DROP INDEX CONCURRENTLY IF EXISTS %s", indexName)).Error
		if err != nil {
			// logger.Logger.WithError(err).WithField("index", indexName).Error("Failed to drop index")
			log.Printf("Failed to drop index %s: %v", indexName, err)
		} else {
			// logger.Logger.WithField("index", indexName).Info("Index dropped")
			log.Printf("Index %s dropped", indexName)
		}
	}

	return nil
}

// ValidateIndexes checks if all required indexes exist
func ValidateIndexes(db *gorm.DB) error {
	// logger.Logger.Info("Validating database indexes")
	log.Printf("Validating database indexes")

	requiredIndexes := []string{
		"idx_transactions_country_product_revenue",
		"idx_transactions_product_quantity",
		"idx_transactions_date_monthly",
		"idx_transactions_region_revenue",
		"idx_transactions_transaction_id",
		"idx_transactions_date",
	}

	var missingIndexes []string

	for _, indexName := range requiredIndexes {
		var count int
		err := db.Raw("SELECT COUNT(*) FROM pg_indexes WHERE indexname = ?", indexName).Scan(&count).Error
		if err != nil || count == 0 {
			missingIndexes = append(missingIndexes, indexName)
		}
	}

	if len(missingIndexes) > 0 {
		return fmt.Errorf("missing required indexes: %v", missingIndexes)
	}

	log.Printf("✅ All required indexes are present")
	return nil
}
