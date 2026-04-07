package routes

import (
	"xyz_api/controllers"
	"xyz_api/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		api.POST("/auth/register", controllers.Register)
		api.POST("/auth/login", controllers.Login)

		protected := api.Group("")
		protected.Use(middlewares.AuthMiddleware())
		{
			// Routes Tim
			protected.POST("/teams", controllers.CreateTeam)
			protected.GET("/teams", controllers.GetTeams)
			protected.PUT("/teams/:id", controllers.UpdateTeam)
			protected.DELETE("/teams/:id", controllers.DeleteTeam)

			// Routes Pemain
			protected.POST("/players", controllers.CreatePlayer)
			protected.GET("/players", controllers.GetPlayers)
			protected.PUT("/players/:id", controllers.UpdatePlayer)
			protected.DELETE("/players/:id", controllers.DeletePlayer)

			// Routes Jadwal & Pertandingan
			protected.POST("/matches", controllers.CreateMatch)
			protected.GET("/matches", controllers.GetMatches)
			protected.PUT("/matches/:id", controllers.UpdateMatch)
			protected.DELETE("/matches/:id", controllers.DeleteMatch)
			protected.POST("/matches/:id/result", controllers.ReportMatchResult)

			// Routes Data Report
			protected.GET("/reports/matches", controllers.GetMatchReports)
		}
	}
}
