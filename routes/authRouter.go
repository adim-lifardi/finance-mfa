package routes

import (
	"finance/controllers"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(incomingRoutes *gin.Engine) {
	// Public routes (tidak butuh token)
	incomingRoutes.POST("/register", controllers.Register())
	incomingRoutes.POST("/login", controllers.Login())
	incomingRoutes.GET("logout", controllers.Logout())
	incomingRoutes.POST("/verify-otp", controllers.VerifyOTP())
	incomingRoutes.POST("resend-otp", controllers.ResendOTP())
}
