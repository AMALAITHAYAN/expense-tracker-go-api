package controllers

import (
	"expense-tracker-go-api/config"
	"expense-tracker-go-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AddTransaction(c *gin.Context) {
	userID := c.GetUint("userID")

	var input models.Transaction

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if input.Title == "" || input.Amount <= 0 || input.Type == "" || input.Category == "" || input.Date == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title, amount, type, category and date are required"})
		return
	}

	if input.Type != "income" && input.Type != "expense" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Type must be income or expense"})
		return
	}

	input.UserID = userID

	config.DB.Create(&input)

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Transaction added successfully",
		"transaction": input,
	})
}

func GetTransactions(c *gin.Context) {
	userID := c.GetUint("userID")

	transactionType := c.Query("type")
	category := c.Query("category")
	date := c.Query("date")
	search := c.Query("search")

	var transactions []models.Transaction

	query := config.DB.Where("user_id = ?", userID)

	if transactionType != "" {
		query = query.Where("type = ?", transactionType)
	}

	if category != "" {
		query = query.Where("category = ?", category)
	}

	if date != "" {
		query = query.Where("date = ?", date)
	}

	if search != "" {
		query = query.Where("title LIKE ?", "%"+search+"%")
	}

	query.Find(&transactions)

	c.JSON(http.StatusOK, transactions)
}

func GetTransactionByID(c *gin.Context) {
	userID := c.GetUint("userID")
	id := c.Param("id")

	var transaction models.Transaction

	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&transaction).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

func UpdateTransaction(c *gin.Context) {
	userID := c.GetUint("userID")
	id := c.Param("id")

	var transaction models.Transaction

	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&transaction).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}

	var input models.Transaction

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if input.Title == "" || input.Amount <= 0 || input.Type == "" || input.Category == "" || input.Date == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title, amount, type, category and date are required"})
		return
	}

	if input.Type != "income" && input.Type != "expense" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Type must be income or expense"})
		return
	}

	transaction.Title = input.Title
	transaction.Amount = input.Amount
	transaction.Type = input.Type
	transaction.Category = input.Category
	transaction.Date = input.Date

	config.DB.Save(&transaction)

	c.JSON(http.StatusOK, gin.H{
		"message":     "Transaction updated successfully",
		"transaction": transaction,
	})
}

func DeleteTransaction(c *gin.Context) {
	userID := c.GetUint("userID")
	id := c.Param("id")

	var transaction models.Transaction

	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&transaction).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}

	config.DB.Delete(&transaction)

	c.JSON(http.StatusOK, gin.H{
		"message": "Transaction deleted successfully",
	})
}

func GetSummary(c *gin.Context) {
	userID := c.GetUint("userID")

	var transactions []models.Transaction

	config.DB.Where("user_id = ?", userID).Find(&transactions)

	var income float64
	var expense float64

	for _, transaction := range transactions {
		if transaction.Type == "income" {
			income += transaction.Amount
		}

		if transaction.Type == "expense" {
			expense += transaction.Amount
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"total_income":  income,
		"total_expense": expense,
		"balance":       income - expense,
	})
}

func GetMonthlySummary(c *gin.Context) {
	userID := c.GetUint("userID")
	month := c.Query("month")

	if month == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Month is required. Example: ?month=2026-05",
		})
		return
	}

	var transactions []models.Transaction

	config.DB.
		Where("user_id = ? AND date LIKE ?", userID, month+"%").
		Find(&transactions)

	var income float64
	var expense float64

	for _, transaction := range transactions {
		if transaction.Type == "income" {
			income += transaction.Amount
		}

		if transaction.Type == "expense" {
			expense += transaction.Amount
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"month":         month,
		"total_income":  income,
		"total_expense": expense,
		"balance":       income - expense,
	})
}

func GetCategorySummary(c *gin.Context) {
	userID := c.GetUint("userID")

	var transactions []models.Transaction

	config.DB.
		Where("user_id = ? AND type = ?", userID, "expense").
		Find(&transactions)

	categoryTotals := make(map[string]float64)

	for _, transaction := range transactions {
		categoryTotals[transaction.Category] += transaction.Amount
	}

	c.JSON(http.StatusOK, gin.H{
		"category_summary": categoryTotals,
	})
}