package main

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"os"

	"finance/database"
	"finance/middleware"
	"finance/routes"
	"finance/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// fungsi untuk generate secret key random
func generateSecretKey(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		log.Fatal("Gagal generate secret key:", err)
	}
	return base64.URLEncoding.EncodeToString(bytes)
}

func main() {
	// Load .env file (kalau ada)
	if err := godotenv.Load(); err != nil {
		log.Println("Tidak menemukan file .env, pakai environment system")
	}
	// Koneksi ke database
	if err := database.Connect(); err != nil {
		log.Fatal("Gagal koneksi ke database:", err)
	}

	// Ambil SECRET_KEY dari env, kalau kosong generate otomatis
	secret := os.Getenv("SECRET_KEY")
	if secret == "" {
		secret = generateSecretKey(32) // panjang 32 byte
		log.Println("SECRET_KEY kosong, generate otomatis:", secret)
	}
	services.SECRET_KEY = secret

	// Inisialisasi DB di service
	services.InitializeDB(database.DB)

	// Setup Gin
	router := gin.Default()

	router.LoadHTMLGlob("templates/*")

	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})
	router.GET("/login", func(c *gin.Context) {
		c.HTML(200, "login.html", nil)
	})
	router.GET("/register", func(c *gin.Context) {
		c.HTML(200, "register.html", nil)
	})
	router.GET("/verify", func(c *gin.Context) {
		c.HTML(200, "verify.html", nil)
	})
	router.GET("/dashboard", func(c *gin.Context) {
		c.HTML(200, "dashboard.html", nil)
	})
	router.GET("/api/dashboard", middleware.AuthMiddleware(), func(c *gin.Context) {
		email := c.GetString("email")
		userType := c.GetString("user_type")
		c.JSON(200, gin.H{
			"email":     email,
			"user_type": userType,
		})
	})
	// Middleware untuk cek login
	auth := router.Group("/", middleware.AuthMiddleware())

	auth.GET("/transactions", func(c *gin.Context) {
		c.HTML(200, "transactions.html", nil)
	})

	auth.GET("/budgets", func(c *gin.Context) {
		c.HTML(200, "budgets.html", nil)
	})

	auth.GET("/reports", func(c *gin.Context) {
		c.HTML(200, "reports.html", nil)
	})

	// Register routes
	routes.AuthRoutes(router)
	routes.UserRoutes(router)
	routes.FinanceRoutes(router)

	// Jalankan server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("Server running on port", port)
	router.SetTrustedProxies(nil)
	router.Run(":" + port)
}
