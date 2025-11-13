package db

import (
	"faberApi/types"
	"log"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	_, err = os.Stat("./database.db")
	if os.IsNotExist(err) {
		_, err := os.Create("./database.db")
		if err != nil {
			log.Fatalf("failed to create database: %v", err)
		}
		log.Println("Database created successfully")
	}

	DB, err = gorm.Open(sqlite.Open("./database.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	// Check connection
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("failed to get database instance: %v", err)
	}

	if err = sqlDB.Ping(); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	err = DB.AutoMigrate(&types.Car{}, &types.CarImage{})
	if err != nil {
		log.Fatalf("failed to migrate tables: %v", err)
	}

	log.Println("SQLite connected ✔")
}

func CreateTables() {
	if err := DB.AutoMigrate(&types.Car{}, &types.CarImage{}); err != nil {
		log.Fatalf("failed to create tables: %v", err)
	}

	log.Println("Tables ready ✔")
}

func FindAllCars() []types.Car {
	var cars []types.Car
	DB.Preload("Images").Find(&cars)
	return cars
}
