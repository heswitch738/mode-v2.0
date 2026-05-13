package model

import "time"

// Invoice 票据
type Invoice struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID      int64     `gorm:"not null;index" json:"shop_id"`
	InvoiceNo   string    `gorm:"size:50;not null" json:"invoice_no"`    // 发票号码
	Type        int8      `gorm:"not null;default:1" json:"type"`        // 1销项发票 2进项发票
	Amount      float64   `gorm:"type:decimal(10,2);not null" json:"amount"`
	TaxAmount   float64   `gorm:"type:decimal(10,2);default:0" json:"tax_amount"` // 税额
	Title       string    `gorm:"size:100;not null" json:"title"`        // 发票抬头
	TaxNo       string    `gorm:"size:50" json:"tax_no"`                 // 税号
	Content     string    `gorm:"size:200" json:"content"`               // 发票内容/摘要
	Status      int8      `gorm:"not null;default:1" json:"status"`      // 1正常 2作废 3红冲
	InvoiceDate string    `gorm:"size:10;not null;index" json:"invoice_date"` // YYYY-MM-DD
	Remark      string    `gorm:"size:200" json:"remark"`
	CreatedBy   int64     `gorm:"default:0" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Invoice) TableName() string { return "invoice" }
