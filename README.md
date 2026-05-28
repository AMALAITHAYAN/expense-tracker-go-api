# Expense Tracker Go API

A RESTful backend API for tracking income and expenses.
Built using Go, Gin, GORM, SQLite, JWT Authentication, and bcrypt password hashing.

## Features

* User registration
* User login
* JWT authentication
* Password hashing using bcrypt
* Add income and expense transactions
* View all user transactions
* View single transaction by ID
* Update transaction
* Delete transaction
* Filter transactions by type
* Filter transactions by category
* Filter transactions by date
* Search transactions by title
* Overall income and expense summary
* Monthly summary
* Category-wise expense summary
* User-specific transaction management

## Tech Stack

* Go
* Gin Framework
* GORM
* SQLite
* JWT
* bcrypt
* Thunder Client / Postman

## Project Structure

expense-tracker-go-api/

├── main.go
├── go.mod
├── go.sum
├── README.md
├── .gitignore

├── config/
│   └── database.go

├── models/
│   ├── user.go
│   └── transaction.go

├── controllers/
│   ├── auth_controller.go
│   └── transaction_controller.go

├── routes/
│   └── routes.go

├── middleware/
│   └── auth_middleware.go

└── utils/
└── password.go

## Installation

Clone the repository:

git clone https://github.com/YOUR_USERNAME/expense-tracker-go-api.git

Go into the project folder:

cd expense-tracker-go-api

Install dependencies:

go mod tidy

Run the project:

go run .

Server will start at:

http://localhost:8080

## API Endpoints

### Public Routes

GET /
Check API status

POST /api/auth/register
Register new user

POST /api/auth/login
Login user and get JWT token

### Protected Routes

These routes require JWT token in the Authorization header.

Authorization: Bearer YOUR_TOKEN_HERE

POST /api/transactions
Add transaction

GET /api/transactions
Get all transactions

GET /api/transactions/:id
Get transaction by ID

PUT /api/transactions/:id
Update transaction

DELETE /api/transactions/:id
Delete transaction

GET /api/summary
Get overall summary

GET /api/summary/monthly?month=2026-05
Get monthly summary

GET /api/summary/category
Get category-wise expense summary

## Filter and Search Examples

GET /api/transactions?type=expense

GET /api/transactions?type=income

GET /api/transactions?category=Food

GET /api/transactions?date=2026-05-28

GET /api/transactions?search=lunch

GET /api/transactions?type=expense&category=Food

## Sample Register Request

{
"name": "Amala",
"email": "[amala@gmail.com](mailto:amala@gmail.com)",
"password": "123456"
}

## Sample Login Request

{
"email": "[amala@gmail.com](mailto:amala@gmail.com)",
"password": "123456"
}

## Sample Login Response

{
"message": "Login successful",
"token": "YOUR_JWT_TOKEN"
}

## Sample Add Transaction Request

{
"title": "Lunch",
"amount": 120,
"type": "expense",
"category": "Food",
"date": "2026-05-28"
}

## Sample Income Transaction

{
"title": "Salary",
"amount": 50000,
"type": "income",
"category": "Job",
"date": "2026-05-28"
}

## Sample Summary Response

{
"balance": 49880,
"total_expense": 120,
"total_income": 50000
}

## Sample Monthly Summary Response

{
"balance": 49880,
"month": "2026-05",
"total_expense": 120,
"total_income": 50000
}

## Sample Category Summary Response

{
"category_summary": {
"Food": 120,
"Travel": 300
}
}

## Validation Rules

* Title is required.
* Amount must be greater than 0.
* Type must be either income or expense.
* Category is required.
* Date is required.
* Protected APIs require JWT token.

## Database

This project uses SQLite.
After running the project, an expense.db file will be created automatically.

The database contains:

* users table
* transactions table

## Future Improvements

* Add pagination
* Add monthly budget limit
* Add export to CSV
* Add dashboard frontend
* Deploy backend online

## Author

Amala Ithayan

## Project Status

Completed basic backend version with authentication, transaction management, filters, summaries, and SQLite database.
