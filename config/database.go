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

func ConnectDB() {
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPass, dbHost, dbPort, dbName)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terhubung ke database: ", err)
	}

	err = database.AutoMigrate(
		&models.Team{},
		&models.Player{},
		&models.MatchStatus{},
		&models.MatchReasonDelete{},
		&models.Match{},
		&models.Goal{},
		&models.User{},
	)
	if err != nil {
		log.Fatal("Gagal migrasi database: ", err)
	}

	SeedAll(database)

	DB = database
	fmt.Println("Database terkoneksi dan berhasil di-migrate!")
}
