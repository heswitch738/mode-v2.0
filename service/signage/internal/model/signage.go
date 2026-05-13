package model

import "time"

// Signage 招牌配置
type Signage struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID          int64     `gorm:"not null;default:1;index" json:"shop_id"`
	Name            string    `gorm:"size:50;not null" json:"name"`
	Location        string    `gorm:"size:100;default:''" json:"location"`
	TemplateType    string    `gorm:"size:30;not null;default:image_carousel" json:"template_type"`
	CategoryID      int64     `gorm:"default:0" json:"category_id"`
	RefreshInterval int       `gorm:"default:30" json:"refresh_interval"`
	Status          int8      `gorm:"default:1" json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Slides []SignageSlide `gorm:"foreignKey:SignageID" json:"slides,omitempty"`
}

func (Signage) TableName() string { return "signage" }

// SignageSlide 招牌内容项
type SignageSlide struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	SignageID int64     `gorm:"not null;index" json:"signage_id"`
	Title     string    `gorm:"size:100;default:''" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`
	ImageURL  string    `gorm:"size:500;default:''" json:"image_url"`
	LinkURL   string    `gorm:"size:500;default:''" json:"link_url"`
	Duration  int       `gorm:"default:5" json:"duration"`
	Sort      int       `gorm:"default:0" json:"sort"`
	Status    int8      `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (SignageSlide) TableName() string { return "signage_slide" }
