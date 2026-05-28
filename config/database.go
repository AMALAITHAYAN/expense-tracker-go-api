package config

import (
	"expense-tracker-go-api/models"
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	database, err := gorm.Open(sqlite.Open("expense.db"), &gorm.Config{})

	if err != nil {
		panic("Failed to connect database")
	}

	fmt.Println("Database connected successfully")

	database.AutoMigrate(&models.User{}, &models.Transaction{})

	DB = database
}