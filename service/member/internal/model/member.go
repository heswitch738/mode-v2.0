package model

import "time"

type Member struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID      int64     `gorm:"not null;default:1;index" json:"shop_id"`
	Name        string    `gorm:"size:50;not null;default:''" json:"name"`
	Phone       string    `gorm:"size:20;not null;default:'';index" json:"phone"`
	Gender      int8      `gorm:"default:0" json:"gender"`
	Birthday    string    `gorm:"size:10;default:''" json:"birthday"`
	Level       int       `gorm:"default:1" json:"level"`
	Points      int       `gorm:"default:0" json:"points"`
	Balance     float64   `gorm:"type:decimal(10,2);default:0" json:"balance"`
	TotalSpent  float64   `gorm:"type:decimal(12,2);default:0" json:"total_spent"`
	VisitCount  int       `gorm:"default:0" json:"visit_count"`
	Status      int8      `gorm:"default:1" json:"status"`
	Remark      string    `gorm:"size:200;default:''" json:"remark"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Member) TableName() string { return "member" }
