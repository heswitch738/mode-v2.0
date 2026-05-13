package model

import "time"

// Notification 通知
type Notification struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID    int64     `gorm:"not null;default:1;index:idx_shop_user" json:"shop_id"`
	UserID    int64     `gorm:"not null;default:0;index:idx_shop_user" json:"user_id"`
	Title     string    `gorm:"size:100;not null" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`
	Type      string    `gorm:"size:30;default:system" json:"type"`
	IsRead    int8      `gorm:"default:0;index" json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

func (Notification) TableName() string { return "notification" }
