package model

import "time"

// Payment 支付记录
type Payment struct {
	ID            int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderNo       string     `gorm:"size:32;not null;index" json:"order_no"`
	ShopID        int64      `gorm:"not null;default:1;index" json:"shop_id"`
	Amount        float64    `gorm:"type:decimal(10,2);not null" json:"amount"`
	Channel       string     `gorm:"size:20;not null" json:"channel"`
	Status        int8       `gorm:"default:0" json:"status"`
	TransactionNo string     `gorm:"size:64;default:''" json:"transaction_no"`
	PaidAt        *time.Time `json:"paid_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (Payment) TableName() string { return "payment" }
