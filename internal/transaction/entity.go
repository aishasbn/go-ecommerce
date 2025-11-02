package transaction

import "time"

type Transaction struct {
	ID         uint      `gorm:"primaryKey"`
	UserID     uint
	AddressID  uint
	TotalPrice int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Items      []TransactionItem `gorm:"-"`
}

type TransactionItem struct {
	ID            uint
	TransactionID uint
	ProductID     uint
	ProductName   string
	PriceAtTime   int64
	Quantity      int
	CreatedAt     time.Time
}
