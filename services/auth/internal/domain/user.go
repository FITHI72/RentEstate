// Package domain — модель предметной области auth-service.
package domain

import "time"

// User — учётная запись пользователя системы.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	FullName     string
	Phone        string
	Role         string // tenant | landlord | admin
	CreatedAt    time.Time
}
