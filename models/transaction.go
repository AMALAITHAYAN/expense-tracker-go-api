package models

type Transaction struct {
	ID       uint    `json:"id" gorm:"primaryKey"`
	Title    string  `json:"title"`
	Amount   float64 `json:"amount"`
	Type     string  `json:"type"`
	Category string  `json:"category"`
	Date     string  `json:"date"`
	UserID   uint    `json:"user_id"`
}