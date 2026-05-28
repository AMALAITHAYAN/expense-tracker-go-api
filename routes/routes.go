package routes

import (
	"expense-tracker-go-api/controllers"
	"expense-tracker-go-api/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(app *gin.Engine) {
	app.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Expense Tracker API is running",
		})
	})

	app.POST("/api/auth/register", controllers.Register)
	app.POST("/api/auth/login", controllers.Login)

	protected := app.Group("/api")
	protected.Use(middleware.AuthMiddleware())

	protected.POST("/transactions", controllers.AddTransaction)
	protected.GET("/transactions", controllers.GetTransactions)
	protected.GET("/transactions/:id", controllers.GetTransactionByID)
	protected.PUT("/transactions/:id", controllers.UpdateTransaction)
	protected.DELETE("/transactions/:id", controllers.DeleteTransaction)

	protected.GET("/summary", controllers.GetSummary)
	protected.GET("/summary/monthly", controllers.GetMonthlySummary)
	protected.GET("/summary/category", controllers.GetCategorySummary)
}