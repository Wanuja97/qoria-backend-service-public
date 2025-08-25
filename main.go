package main

import (
	"backend-service/configs"
	"backend-service/controllers"
	"backend-service/database"
	"backend-service/logger"
	"backend-service/middleware"
	"backend-service/routes"
	"backend-service/services"
	"net/http"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

var (
	server *gin.Engine

	AuthController      controllers.AuthController
	AuthRouteController routes.AuthRouteController

	DashboardController      controllers.DashboardController
	DashboardRouteController routes.DashboardRouteController

	ETLController      controllers.ETLController
	ETLRouteController routes.ETLRouteController

	AuthMiddleware   *middleware.AuthMiddleware
	SchedulerService *services.SchedulerService
)

func init() {
	// Initializing Logger instance
	logger.InitializeLogger()
	logger.Logger.Info("Starting initialization")

	config, err := configs.LoadConfig(".")
	if err != nil {
		logger.Logger.WithError(err).Error("Failed to load environment variables")
	}
	logger.Logger.Info("Environment variables loaded successfully")

	setLogLevel(config.AppEnv)
	database.InitDatabase(&config)
	// database.InitRedis(config.RedisAddr)
	initializeETLScheduler(config)
	initializeMiddleware(&config)
	initializeControllers(config)

	server = setupServer()
}

func initializeControllers(config configs.Config) {
	logger.Logger.Debug("Initializing controllers")

	AuthController = controllers.NewAuthController(database.DB, &config)
	AuthRouteController = routes.NewRouteAuthController(AuthController)

	DashboardController = controllers.NewDashboardController(database.DB, &config)
	DashboardRouteController = routes.NewRouteDashboardController(DashboardController, AuthMiddleware)

	// etlService := services.NewETLService(database.DB, &config)
	// ETL Pattern (Same Structure):
	ETLController = controllers.NewETLController(database.DB, &config, SchedulerService)
	ETLRouteController = routes.NewETLRouteController(ETLController)

	logger.Logger.Debug("Controllers initialized")
}
func initializeMiddleware(config *configs.Config) {
	logger.Logger.Debug("Initializing middleware")
	AuthMiddleware = middleware.NewAuthMiddleware(config)
	logger.Logger.Debug("Middleware initialized")
}

func setupServer() *gin.Engine {
	server := gin.Default()
	server.Use(RemoveTrailingSlash())

	return server
}

func RemoveTrailingSlash() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path != "/" && strings.HasSuffix(c.Request.URL.Path, "/") {
			newPath := strings.TrimSuffix(c.Request.URL.Path, "/")
			c.Redirect(http.StatusMovedPermanently, newPath)
		}
	}
}

func setLogLevel(env string) {
	switch env {
	case "development":
		logger.Logger.SetLevel(logrus.DebugLevel)
	case "staging":
		logger.Logger.SetLevel(logrus.InfoLevel)
	case "production":
		logger.Logger.SetLevel(logrus.WarnLevel)
	default:
		logger.Logger.SetLevel(logrus.InfoLevel)
	}
	logger.Logger.WithField("environment", env).Info("Log level set based on environment")
}

// @BasePath /api/v1
func main() {

	config, err := configs.LoadConfig(".")
	if err != nil {
		logger.Logger.WithError(err).Error("Could not load environment variables")
	}

	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = false
	corsConfig.AllowOrigins = []string{config.ClientOrigin}
	corsConfig.AllowCredentials = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type",
		"Authorization"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}

	server.Use(cors.New(corsConfig))
	// server.Use(middleware.NewRateLimiter("20-M", database.RedisClient)) // global limiter

	router := server.Group("/api/v1")
	router.GET("/healthchecker", func(ctx *gin.Context) {
		message := "Welcome to Golang with Gorm and Postgres"
		ctx.JSON(http.StatusOK, gin.H{"status": "success", "message": message})
		logger.Logger.Info("Health check endpoint accessed")
	})

	DashboardRouteController.RegisterDashboardRoutes(router)
	ETLRouteController.RegisterETLRoutes(router)
	AuthRouteController.RegisterAuthRoutes(router)

	logger.Logger.WithField("port", config.ServerPort).Info("Starting server with ETL capabilities")

	logger.Logger.Error(server.Run(":" + config.ServerPort))
}

// func initializeETLScheduler(config configs.Config) {
// 	logger.Logger.Debug("Initializing ETL scheduler")

// 	SchedulerService = services.NewSchedulerService(database.DB, &config)

// 	// Start the scheduler
// 	if err := SchedulerService.Start(); err != nil {
// 		logger.Logger.WithError(err).Error("Failed to start scheduler")
// 	} else {
// 		logger.Logger.Info("✅ ETL scheduler started - runs daily at 23:59")
// 	}

// 	// Create CSV directories
// 	schedulerService.CreateDirectories()

// 	// Schedule ETL job for 23:59 daily
// 	c := cron.New()
// 	c.AddFunc("59 23 * * *", func() {
// 		logger.Logger.Info("Starting scheduled ETL job")
// 		res, err := schedulerService.ProcessCSVDirectory("./etl/csv")
// 		if err != nil {
// 			logger.Logger.WithError(err).Error("Scheduled ETL job failed")
// 		}
// 		logger.Logger.WithField("result", res).Info("Scheduled ETL job completed")
// 	})
// 	c.Start()

// 	logger.Logger.Info("ETL scheduler initialized - runs daily at 23:59")
// }

func initializeETLScheduler(config configs.Config) {
	logger.Logger.Debug("Initializing ETL scheduler")

	// Create and assign to global variable
	SchedulerService = services.NewSchedulerService(database.DB, &config)

	// Start the scheduler (handles cron internally)
	if err := SchedulerService.Start(); err != nil {
		logger.Logger.WithError(err).Error("Failed to start scheduler")
		return
	}

	logger.Logger.Info("✅ ETL scheduler started successfully")
}
