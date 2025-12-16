package services

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	jwt "github.com/golang-jwt/jwt/v4"
)

type SignedDetails struct {
	Email    string `json:"email"`
	UserType string `json:"user_type"`
	UserID   int    `json:"user_id"`
	jwt.RegisteredClaims
}

var SECRET_KEY string
var DB *sql.DB

func InitializeDB(db *sql.DB) {
	DB = db
}

func GenerateAllTokens(email, userType string, userID int) (signedToken string, signedRefreshToken string, err error) {
	claims := &SignedDetails{
		Email:    email,
		UserType: userType,
		UserID:   userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)), // token 1 hari
		},
	}

	refreshClaims := &SignedDetails{
		Email:    email,
		UserType: userType,
		UserID:   userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 168)), // refresh token 7 hari
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(SECRET_KEY))
	if err != nil {
		return "", "", err
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(SECRET_KEY))
	if err != nil {
		return "", "", err
	}

	return token, refreshToken, nil
}

// Validasi token
func ValidateToken(signedToken string) (*SignedDetails, string) {
	token, err := jwt.ParseWithClaims(
		signedToken,
		&SignedDetails{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(SECRET_KEY), nil
		},
	)

	if err != nil {
		return nil, err.Error()
	}

	claims, ok := token.Claims.(*SignedDetails)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token").Error()
	}

	// cek expired
	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, "token expired"
	}

	return claims, ""
}

func UpdateAllTokens(token string, refreshToken string, userID int) error {
	if DB == nil {
		return fmt.Errorf("database is not initialized")
	}

	query := `
        UPDATE users
        SET token = ?, refresh_token = ?, updated_at = NOW()
        WHERE id = ?
    `

	_, err := DB.Exec(query, token, refreshToken, userID)
	if err != nil {
		log.Println("Update token error:", err)
		return err
	}

	return nil
}
