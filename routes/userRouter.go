package routes

import (
	"finance/controllers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(incomingRoutes *gin.Engine) {
	// Protected routes (butuh token)
	protected := incomingRoutes.Group("/users")

	// GET /users -> ambil semua user (hanya ADMIN)
	protected.GET("/", controllers.GetAllUsers())

	// GET /users/:id -> ambil detail user tertentu
	protected.GET("/:id", controllers.GetUser())
}
