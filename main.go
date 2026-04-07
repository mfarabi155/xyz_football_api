package main

import (
	"log"
	"os"
	"xyz_api/config"
	"xyz_api/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// @title XYZ Football API
// @version 1.0
// @description REST API untuk manajemen tim sepak bola amatir.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@xyzfootball.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Masukkan token JWT Anda dengan format: Bearer <token_anda>

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file. Pastikan file .env ada!")
	}

	config.ConnectDB()

	r := gin.Default()

	routes.SetupRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
