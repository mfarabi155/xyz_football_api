package config

import (
	"fmt"
	"log"
	"os"
	"xyz_api/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPass, dbHost, dbPort, dbName,
	)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terkoneksi ke database! Error: ", err)
	}

	err = database.AutoMigrate(&models.Team{}, &models.Player{}, &models.Match{}, &models.Goal{}, &models.User{})
	if err != nil {
		log.Fatal("Gagal migrasi database: ", err)
	}

	DB = database
	log.Println("Database berhasil terkoneksi!")
}
