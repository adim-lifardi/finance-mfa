package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"finance/database"
	"finance/models"

	"github.com/gin-gonic/gin"
)

func AddTransaction() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input models.Transaction
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}
		// user_id comes from JWT context
		userID := c.GetInt("user_id")
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		if input.Type != "income" && input.Type != "expense" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "type must be 'income' or 'expense'"})
			return
		}
		if input.Date == "" {
			input.Date = time.Now().Format("2006-01-02")
		}
		_, err := database.DB.Exec(`
			INSERT INTO transactions (user_id, type, category, amount, note, date)
			VALUES (?, ?, ?, ?, ?, ?)
		`, userID, input.Type, input.Category, input.Amount, input.Note, input.Date)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save transaction"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Transaction added"})
	}
}

func ListTransactions() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		// Filters: start_date, end_date, type, category
		start := c.Query("start_date")
		end := c.Query("end_date")
		t := c.Query("type")
		cat := c.Query("category")

		query := `SELECT id, type, category, amount, note, date FROM transactions WHERE user_id=?`
		args := []interface{}{userID}

		if t != "" {
			query += ` AND type=?`
			args = append(args, t)
		}
		if cat != "" {
			query += ` AND category=?`
			args = append(args, cat)
		}
		if start != "" {
			query += ` AND date >= ?`
			args = append(args, start)
		}
		if end != "" {
			query += ` AND date <= ?`
			args = append(args, end)
		}
		query += ` ORDER BY date DESC, id DESC`

		rows, err := database.DB.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		defer rows.Close()

		var list []models.Transaction
		for rows.Next() {
			var t models.Transaction
			if err := rows.Scan(&t.ID, &t.Type, &t.Category, &t.Amount, &t.Note, &t.Date); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Scan error"})
				return
			}
			t.UserID = userID
			list = append(list, t)
		}
		c.JSON(http.StatusOK, gin.H{"transactions": list})
	}
}

func UpdateTransaction() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ambil id dari URL
		idParam := c.Param("id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
			return
		}

		// Bind input JSON
		var input models.Transaction
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
			return
		}

		// Update ke DB
		query := `
			UPDATE transactions
			SET type = ?, category = ?, amount = ?, note = ?, date = ?, updated_at = NOW()
			WHERE id = ?
		`
		_, err = database.DB.Exec(query,
			input.Type,
			input.Category,
			input.Amount,
			input.Note,
			input.Date,
			id,
		)

		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi tidak ditemukan"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update transaksi"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Transaksi berhasil diupdate"})
	}
}

func DeleteTransaction() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		id := c.Param("id")
		res, err := database.DB.Exec(`DELETE FROM transactions WHERE id=? AND user_id=?`, id, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete"})
			return
		}
		aff, _ := res.RowsAffected()
		if aff == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Transaction deleted"})
	}
}

func SetBudget() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input models.Budget
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}
		userID := c.GetInt("user_id")
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		if input.Month == "" {
			// default current month
			input.Month = time.Now().Format("2006-01")
		}
		monthDate := input.Month + "-01"

		// Upsert: if exists, update; else insert
		_, err := database.DB.Exec(`
			INSERT INTO budgets (user_id, category, limit_amount, month)
			VALUES (?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE limit_amount=VALUES(limit_amount)
		`, userID, input.Category, input.LimitAmount, monthDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to set budget"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Budget saved"})
	}
}

func ListBudgets() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		month := c.Query("month") // "YYYY-MM"
		var rows *sql.Rows
		var err error

		if month == "" {
			rows, err = database.DB.Query(`
				SELECT id, category, limit_amount, DATE_FORMAT(month, '%Y-%m') 
				FROM budgets WHERE user_id=? ORDER BY month DESC, category ASC
			`, userID)
		} else {
			rows, err = database.DB.Query(`
				SELECT id, category, limit_amount, DATE_FORMAT(month, '%Y-%m')
				FROM budgets WHERE user_id=? AND month = STR_TO_DATE(?, '%Y-%m-%d')
				ORDER BY category ASC
			`, userID, month+"-01")
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		defer rows.Close()

		var list []models.Budget
		for rows.Next() {
			var b models.Budget
			if err := rows.Scan(&b.ID, &b.Category, &b.LimitAmount, &b.Month); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Scan error"})
				return
			}
			b.UserID = userID
			list = append(list, b)
		}
		c.JSON(http.StatusOK, gin.H{"budgets": list})
	}
}

func UpdateBudget() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		id := c.Param("id")
		var input struct {
			LimitAmount float64 `json:"limit_amount"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}
		res, err := database.DB.Exec(`
			UPDATE budgets SET limit_amount=? WHERE id=? AND user_id=?
		`, input.LimitAmount, id, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update budget"})
			return
		}
		aff, _ := res.RowsAffected()
		if aff == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Budget not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Budget updated"})
	}
}

func DeleteBudget() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		id := c.Param("id")
		res, err := database.DB.Exec(`DELETE FROM budgets WHERE id=? AND user_id=?`, id, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete budget"})
			return
		}
		aff, _ := res.RowsAffected()
		if aff == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Budget not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Budget deleted"})
	}
}

func MonthlyReport() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		month := c.Query("month") // "YYYY-MM"
		if month == "" {
			month = time.Now().Format("2006-01")
		}
		monthStart := month + "-01"
		monthEnd, err := endOfMonth(monthStart)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid month format"})
			return
		}

		// Totals
		var totalIncome, totalExpense float64
		err = database.DB.QueryRow(`
			SELECT IFNULL(SUM(amount),0) FROM transactions
			WHERE user_id=? AND type='income' AND date BETWEEN ? AND ?
		`, userID, monthStart, monthEnd).Scan(&totalIncome)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Income query error"})
			return
		}
		err = database.DB.QueryRow(`
			SELECT IFNULL(SUM(amount),0) FROM transactions
			WHERE user_id=? AND type='expense' AND date BETWEEN ? AND ?
		`, userID, monthStart, monthEnd).Scan(&totalExpense)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Expense query error"})
			return
		}

		// By category
		rows, err := database.DB.Query(`
			SELECT type, category, IFNULL(SUM(amount),0) as total
			FROM transactions
			WHERE user_id=? AND date BETWEEN ? AND ?
			GROUP BY type, category
			ORDER BY type, total DESC
		`, userID, monthStart, monthEnd)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Category query error"})
			return
		}
		var cats []models.CategorySummary
		for rows.Next() {
			var cs models.CategorySummary
			if err := rows.Scan(&cs.Type, &cs.Category, &cs.Total); err != nil {
				rows.Close()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Scan error"})
				return
			}
			cats = append(cats, cs)
		}
		rows.Close()

		// Daily balances (cumulative)
		rows, err = database.DB.Query(`
			SELECT date,
			       IFNULL(SUM(CASE WHEN type='income' THEN amount END),0) AS income,
			       IFNULL(SUM(CASE WHEN type='expense' THEN amount END),0) AS expense
			FROM transactions
			WHERE user_id=? AND date BETWEEN ? AND ?
			GROUP BY date
			ORDER BY date ASC
		`, userID, monthStart, monthEnd)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Daily query error"})
			return
		}
		var daily []models.DailyBalance
		var cumulative float64
		for rows.Next() {
			var d models.DailyBalance
			if err := rows.Scan(&d.Date, &d.Income, &d.Expense); err != nil {
				rows.Close()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Scan error"})
				return
			}
			cumulative += d.Income - d.Expense
			d.Balance = cumulative
			daily = append(daily, d)
		}
		rows.Close()

		report := models.MonthlyReport{
			Month:         month,
			TotalIncome:   totalIncome,
			TotalExpense:  totalExpense,
			EndingBalance: totalIncome - totalExpense,
			ByCategory:    cats,
			DailyBalances: daily,
		}
		c.JSON(http.StatusOK, report)
	}
}

func endOfMonth(start string) (string, error) {
	t, err := time.Parse("2006-01-02", start)
	if err != nil {
		return "", err
	}
	// Add one month, then go to last day of previous month
	nextMonth := t.AddDate(0, 1, 0)
	end := time.Date(nextMonth.Year(), nextMonth.Month(), 1, 0, 0, 0, 0, time.UTC).Add(-24 * time.Hour)
	return end.Format("2006-01-02"), nil
}
