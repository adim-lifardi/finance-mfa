package controllers

import (
	"database/sql"
	"finance/database"
	"finance/models"
	"finance/services"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func verifyPassword(hashed, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain)) == nil
}

func Register() gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
			return
		}

		// Validasi panjang password
		if len(user.Password) < 6 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Password minimal 6 karakter"})
			return
		}

		// Cek apakah username sudah ada
		var count int
		err := database.DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", user.Username).Scan(&count)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		if count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Username sudah digunakan"})
			return
		}

		// Cek apakah email sudah ada
		err = database.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", user.Email).Scan(&count)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		if count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Email sudah digunakan"})
			return
		}

		// Hash password (gunakan bcrypt)
		hashedPass, err := hashPassword(user.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal hashing password"})
			return
		}
		user.Password = hashedPass

		// Insert user baru
		res, err := database.DB.Exec(`
			INSERT INTO users (username, email, password, phone, user_type, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, NOW(), NOW())
		`, user.Username, user.Email, user.Password, user.Phone, user.UserType)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat user baru"})
			return
		}

		id, _ := res.LastInsertId()
		user.UserID = int(id)

		c.JSON(http.StatusOK, gin.H{
			"message": "Registrasi berhasil",
			"user_id": user.UserID,
		})
	}
}

func Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Identifier string `json:"identifier"`
			Password   string `json:"password"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		var dbUser models.User
		err := database.DB.QueryRow(`
            SELECT user_id, username, email, password, user_type
            FROM users
    		WHERE email = ? OR username = ?
        `, input.Identifier, input.Identifier).Scan(&dbUser.UserID, &dbUser.Username, &dbUser.Email, &dbUser.Password, &dbUser.UserType)

		if err == sql.ErrNoRows || !verifyPassword(dbUser.Password, input.Password) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Email atau password salah"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		otp := services.GenerateOTP(6)
		_, err = database.DB.Exec(`
			UPDATE users SET otp_code = ?, otp_expiry = DATE_ADD(NOW(), INTERVAL 2 MINUTE)
			WHERE user_id = ?
		`, otp, dbUser.UserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal simpan OTP"})
			return
		}

		token, _, err := services.GenerateAllTokens(dbUser.Email, dbUser.UserType, dbUser.UserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal generate token"})
			return
		}

		c.SetCookie("token", token, 3600, "/", "localhost", false, true)

		if err := services.SendEmailOTP(dbUser.Email, otp); err != nil {
			log.Println("Send OTP email error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal kirim OTP"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "OTP dikirim ke email"})
	}
}

func Logout() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Hapus cookie token dengan set maxAge = -1
		c.SetCookie("token", "", -1, "/", "localhost", false, true)

		// Bisa juga hapus refresh_token jika kamu pakai
		c.SetCookie("refresh_token", "", -1, "/", "localhost", false, true)

		c.Redirect(http.StatusFound, "/")

	}
}

func VerifyOTP() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Identifier string `json:"identifier"`
			OTP        string `json:"otp"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		var dbUser models.User
		err := database.DB.QueryRow(`
			SELECT user_id, otp_code, otp_expiry, user_type
			FROM users
			WHERE email = ? OR username = ?
		`, input.Identifier, input.Identifier).Scan(
			&dbUser.UserID,
			&dbUser.OTPCode,
			&dbUser.OTPExpiry,
			&dbUser.UserType,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User tidak ditemukan"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		// Validasi OTP
		if dbUser.OTPCode != input.OTP || time.Now().After(dbUser.OTPExpiry) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "OTP salah atau kadaluarsa"})
			return
		}

		// Generate token & refresh token pakai services
		token, refreshToken, err := services.GenerateAllTokens(input.Identifier, dbUser.UserType, dbUser.UserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal generate token"})
			return
		}

		// Update token di DB
		_ = services.UpdateAllTokens(token, refreshToken, dbUser.UserID)

		// Simpan token ke cookie
		c.SetCookie("token", token, 3600, "/", "localhost", false, true)

		// Hapus OTP setelah berhasil
		_, _ = database.DB.Exec(`UPDATE users SET otp_code = NULL, otp_expiry = NULL WHERE user_id = ?`, dbUser.UserID)

		c.JSON(http.StatusOK, gin.H{"message": "Login berhasil"})
	}
}

func ResendOTP() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Identifier string `json:"identifier"` // bisa email atau username
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
			return
		}

		var dbUser models.User
		err := database.DB.QueryRow(`
			SELECT user_id, email FROM users
			WHERE email = ? OR username = ?
		`, input.Identifier, input.Identifier).Scan(&dbUser.UserID, &dbUser.Email)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User tidak ditemukan"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		// Generate OTP baru
		otp := services.GenerateOTP(6)

		// Simpan OTP baru dengan expiry 2 menit
		expiry := time.Now().Add(2 * time.Minute)
		_, err = database.DB.Exec(`
			UPDATE users SET otp_code = ?, otp_expiry = ? WHERE user_id = ?
		`, otp, expiry, dbUser.UserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update OTP"})
			return
		}

		// Kirim OTP via email
		if err := services.SendEmailOTP(dbUser.Email, otp); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal kirim OTP"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "OTP baru sudah dikirim"})
	}
}

func GetAllUsers() gin.HandlerFunc {
	return func(c *gin.Context) {
		userType := c.GetString("user_type")
		if userType != "ADMIN" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
			return
		}

		rows, err := database.DB.Query(`
			SELECT user_id, username, email, phone, user_type, created_at
			FROM users
		`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		defer rows.Close()

		var users []models.User
		for rows.Next() {
			var u models.User
			if err := rows.Scan(&u.UserID, &u.Username, &u.Email, &u.Phone, &u.UserType, &u.CreatedAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "scan error"})
				return
			}
			users = append(users, u)
		}

		c.JSON(http.StatusOK, users)
	}
}

func GetUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var user models.User
		err := database.DB.QueryRow(`
			SELECT user_id, username, email, phone, user_type, created_at
			FROM users WHERE user_id = ?
		`, id).Scan(&user.UserID, &user.Username, &user.Email, &user.Phone, &user.UserType, &user.CreatedAt)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		if err != nil {
			log.Println("GetUser DB error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}

		c.JSON(http.StatusOK, user)
	}
}
