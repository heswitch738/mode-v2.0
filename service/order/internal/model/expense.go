package model

import "time"

// Expense 支出记录
type Expense struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID      int64     `gorm:"not null;index" json:"shop_id"`
	Category    string    `gorm:"size:50;not null" json:"category"`     // 食材采购/人工/房租/水电/设备/其他
	Amount      float64   `gorm:"type:decimal(10,2);not null" json:"amount"`
	Description string    `gorm:"size:200" json:"description"`
	ExpenseDate string    `gorm:"size:10;not null;index" json:"expense_date"` // YYYY-MM-DD
	CreatedBy   int64     `gorm:"default:0" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Expense) TableName() string { return "expense" }
