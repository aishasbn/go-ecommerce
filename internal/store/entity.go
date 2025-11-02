package store

import "time"

type Store struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:255"`
	UserID    uint      `gorm:"uniqueIndex"` // 1 user = 1 store
	CreatedAt time.Time
	UpdatedAt time.Time
}