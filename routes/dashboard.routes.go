package routes

import (
	"backend-service/controllers"
	"backend-service/middleware"

	"github.com/gin-gonic/gin"
)

type DashboardRouteController struct {
	dashboardController controllers.DashboardController
	authMiddleware      *middleware.AuthMiddleware
}

func NewRouteDashboardController(
	dashboardController controllers.DashboardController,
	authMiddleware *middleware.AuthMiddleware,
) DashboardRouteController {
	return DashboardRouteController{
		dashboardController: dashboardController,
		authMiddleware:      authMiddleware,
	}
}

func (rc *DashboardRouteController) RegisterDashboardRoutes(rg *gin.RouterGroup) {
	// Apply auth middleware to the entire dashboard group
	router := rg.Group("dashboard", rc.authMiddleware.RequireAuth())

	router.GET("/country-revenue", rc.dashboardController.CountryRevenue)
	router.GET("/top-products", rc.dashboardController.TopProducts)
	router.GET("/monthly-sales", rc.dashboardController.MonthlySales)
	router.GET("/top-regions", rc.dashboardController.TopRegions)
	router.GET("/summary", rc.dashboardController.Summary)
	router.GET("/overview", rc.dashboardController.Overview)

	filterRoutes := router.Group("/filters")
	{
		filterRoutes.GET("/countries", rc.dashboardController.GetUniqueCountries)
		filterRoutes.GET("/categories", rc.dashboardController.GetUniqueCategories)
		filterRoutes.GET("/date-ranges", rc.dashboardController.GetDateRanges)
	}
}
