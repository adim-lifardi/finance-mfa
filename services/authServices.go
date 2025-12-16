package services

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	gomail "gopkg.in/gomail.v2"
)

// Pastikan user_type sesuai dengan role yang diizinkan
func CheckUserType(c *gin.Context, role string) error {
	userType := c.GetString("user_type")
	if userType != role {
		return errors.New("Tidak dapat mengakses")
	}
	return nil
}

// Pastikan user hanya bisa akses resource miliknya sendiri
func MatchUserTypeToUid(c *gin.Context, userId string) error {
	userType := c.GetString("user_type")
	uid := c.GetString("user_id") // konsisten dengan middleware

	if userType == "USER" && uid != userId {
		return errors.New("Unauthorized to access this resource")
	}

	if userType == "ADMIN" {
		return nil
	}

	return errors.New("Tidak dapat mengakses")
}

func GenerateOTP(length int) string {
	digits := "0123456789"
	rand.Seed(time.Now().UnixNano())
	otp := make([]byte, length)
	for i := range otp {
		otp[i] = digits[rand.Intn(len(digits))]
	}
	return string(otp)
}

func SendEmailOTP(to string, otp string) error {
	email := os.Getenv("GMAIL_EMAIL")
	appPassword := os.Getenv("GMAIL_APP_PASSWORD")

	if email == "" || appPassword == "" {
		return fmt.Errorf("GMAIL_EMAIL atau GMAIL_APP_PASSWORD tidak diset")
	}

	m := gomail.NewMessage()
	m.SetHeader("From", email)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Kode OTP Login")
	m.SetBody("text/plain", fmt.Sprintf("Kode OTP Anda adalah: %s", otp))

	// Gmail SMTP
	d := gomail.NewDialer("smtp.gmail.com", 587, email, appPassword)

	return d.DialAndSend(m)
}
