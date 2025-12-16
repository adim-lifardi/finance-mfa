package routes

import (
	"finance/controllers"
	"finance/middleware"

	"github.com/gin-gonic/gin"
)

func FinanceRoutes(r *gin.Engine) {
	api := r.Group("/api", middleware.AuthMiddleware())

	// Transactions
	api.POST("/transactions", controllers.AddTransaction())
	api.GET("/transactions", controllers.ListTransactions())
	api.DELETE("/transactions/:id", controllers.DeleteTransaction())
	api.PUT("/transactions/:id", controllers.UpdateTransaction())

	// Budgets
	api.POST("/budgets", controllers.SetBudget())
	api.GET("/budgets", controllers.ListBudgets())
	api.PUT("/budgets/:id", controllers.UpdateBudget())
	api.DELETE("/budgets/:id", controllers.DeleteBudget())

	// Reports
	api.GET("/reports/monthly", controllers.MonthlyReport())
}
