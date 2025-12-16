package models

type Transaction struct {
	ID       int     `json:"id"`
	UserID   int     `json:"user_id"`
	Type     string  `json:"type"`
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Note     string  `json:"note"`
	Date     string  `json:"date"`
}

type Budget struct {
	ID          int     `json:"id"`
	UserID      int     `json:"user_id"`
	Category    string  `json:"category"`
	LimitAmount float64 `json:"limit_amount"`
	Month       string  `json:"month"`
}

type MonthlyReport struct {
	Month         string            `json:"month"`
	TotalIncome   float64           `json:"total_income"`
	TotalExpense  float64           `json:"total_expense"`
	EndingBalance float64           `json:"ending_balance"`
	ByCategory    []CategorySummary `json:"by_category"`
	DailyBalances []DailyBalance    `json:"daily_balances"`
}

type CategorySummary struct {
	Type     string  `json:"type"` // income/expense
	Category string  `json:"category"`
	Total    float64 `json:"total"`
}

type DailyBalance struct {
	Date    string  `json:"date"`
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Balance float64 `json:"balance"`
}
