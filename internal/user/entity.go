package user

import "time"

type User struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:100"`
	Email     string    `gorm:"size:100;uniqueIndex"`
	Phone     string    `gorm:"size:20;uniqueIndex"`
	Password  string    `gorm:"size:255"`
	IsAdmin   bool      `gorm:"default:false"`
	CreatedAt time.Time
	UpdatedAt time.Time
}