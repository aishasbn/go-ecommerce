package product

import "time"

type Product struct {
	ID          uint      `gorm:"primaryKey"`
	StoreID     uint
	Name        string    `gorm:"size:255"`
	Description string
	Price       int64
	Stock       int
	CategoryID  uint
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
