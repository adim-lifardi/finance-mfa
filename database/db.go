package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func Connect() error {
	// Ambil konfigurasi dari environment variable
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	// Default port jika kosong
	if dbPort == "" {
		dbPort = "3306"
	}

	// Validasi minimal
	if dbUser == "" || dbHost == "" || dbName == "" {
		return fmt.Errorf("DB_USER, DB_HOST, dan DB_NAME wajib diisi")
	}

	// DSN MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4",
		dbUser, dbPass, dbHost, dbPort, dbName)

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("error membuka koneksi database: %w", err)
	}

	// Test koneksi
	if err = DB.Ping(); err != nil {
		return fmt.Errorf("tidak dapat terkoneksi ke database: %w", err)
	}

	log.Println("Database MySQL connected successfully")
	return nil
}
