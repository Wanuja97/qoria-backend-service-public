package routes

import (
	"backend-service/controllers"

	"github.com/gin-gonic/gin"
)

type AuthRouteController struct {
	authController controllers.AuthController
}

func NewRouteAuthController(authController controllers.AuthController) AuthRouteController {
	return AuthRouteController{authController}
}

func (rc *AuthRouteController) RegisterAuthRoutes(rg *gin.RouterGroup) {
	router := rg.Group("auth")

	// router.Use(middleware.NewRateLimiter(5, 5*time.Minute, database.RedisClient))
	{
		router.POST("/login", rc.authController.Login)
		router.POST("/signup", rc.authController.Signup)
	}
}
