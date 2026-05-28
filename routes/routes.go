package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mtaupiq/ayo-technical-test-backend/controllers"
	"github.com/mtaupiq/ayo-technical-test-backend/middleware"
	"github.com/mtaupiq/ayo-technical-test-backend/repositories"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/mtaupiq/ayo-technical-test-backend/docs"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Apply Rate Limiter Middleware
	r.Use(middleware.RateLimiterMiddleware())

	// Init repositories
	userRepo := repositories.NewUserRepository()
	teamRepo := repositories.NewTeamRepository()
	playerRepo := repositories.NewPlayerRepository()
	matchRepo := repositories.NewMatchRepository()
	reportRepo := repositories.NewReportRepository()

	// Init controllers
	authController := controllers.NewAuthController(userRepo)
	teamController := controllers.NewTeamController(teamRepo)
	playerController := controllers.NewPlayerController(playerRepo, teamRepo)
	matchController := controllers.NewMatchController(matchRepo, teamRepo, playerRepo)
	reportController := controllers.NewReportController(reportRepo)

	// Swagger Documentation Route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api")
	{
		// Public Routes
		api.POST("/register", authController.Register)
		api.POST("/login", authController.Login)

		// Protected Routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// Teams
			protected.GET("/teams", teamController.FindAll)
			protected.GET("/teams/:id", teamController.FindByID)
			protected.POST("/teams", teamController.Create)
			protected.PUT("/teams/:id", teamController.Update)
			protected.DELETE("/teams/:id", teamController.Delete)

			// Players
			protected.GET("/players", playerController.FindAll)
			protected.GET("/players/:id", playerController.FindByID)
			protected.POST("/players", playerController.Create)
			protected.PUT("/players/:id", playerController.Update)
			protected.DELETE("/players/:id", playerController.Delete)

			// Matches
			protected.GET("/matches", matchController.FindAll)
			protected.POST("/matches", matchController.Create)
			protected.POST("/matches/:id/report", matchController.ReportMatch)

			// Reports
			protected.GET("/reports/matches", reportController.GetReports)
		}
	}

	return r
}
