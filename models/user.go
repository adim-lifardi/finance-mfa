package models

import "time"

type User struct {
	UserID       int       `json:"user_id" db:"user_id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	Password     string    `json:"password,omitempty" db:"password"`
	Phone        string    `json:"phone" db:"phone"`
	UserType     string    `json:"user_type" db:"user_type"`
	Token        string    `json:"token,omitempty" db:"token"`
	RefreshToken string    `json:"refresh_token,omitempty" db:"refresh_token"`
	OTPCode      string    `json:"otp_code,omitempty" db:"otp_code"`
	OTPExpiry    time.Time `json:"otp_expiry,omitempty" db:"otp_expiry"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}
