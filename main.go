package main

import (
	"expense-tracker-go-api/config"
	"expense-tracker-go-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()

	app := gin.Default()

	routes.SetupRoutes(app)

	app.Run(":8080")
}