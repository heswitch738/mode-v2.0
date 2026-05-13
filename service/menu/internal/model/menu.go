package model

import "time"

// Category 菜品分类
type Category struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID    int64     `gorm:"not null;default:1;index" json:"shop_id"`
	Name      string    `gorm:"size:50;not null" json:"name"`
	Icon      string    `gorm:"size:500;default:''" json:"icon"`
	Sort      int       `gorm:"default:0" json:"sort"`
	Status    int8      `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Category) TableName() string { return "category" }

// Dish 菜品
type Dish struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID      int64     `gorm:"not null;default:1;index" json:"shop_id"`
	CategoryID  int64     `gorm:"not null;index" json:"category_id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Image       string    `gorm:"size:500;default:''" json:"image"`
	BasePrice   float64   `gorm:"type:decimal(10,2);not null" json:"base_price"`
	Status      int8      `gorm:"default:1" json:"status"`
	DishType    int8      `gorm:"default:1" json:"dish_type"` // 1单品 2套餐
	TimeLimit   string    `gorm:"type:json" json:"time_limit"`
	Sort        int       `gorm:"default:0" json:"sort"`
	SalesCount  int       `gorm:"default:0" json:"sales_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Category  *Category   `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Specs     []DishSpec  `gorm:"foreignKey:DishID" json:"specs,omitempty"`
	Extras    []DishExtra `gorm:"foreignKey:DishID" json:"extras,omitempty"`
	ComboItems []ComboItem `gorm:"foreignKey:ComboID" json:"combo_items,omitempty"`
}

func (Dish) TableName() string { return "dish" }

// DishSpec 菜品规格
type DishSpec struct {
	ID        int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	DishID    int64   `gorm:"not null;index" json:"dish_id"`
	Name      string  `gorm:"size:50;not null" json:"name"`
	PriceDiff float64 `gorm:"type:decimal(10,2);default:0" json:"price_diff"`
	IsDefault int8    `gorm:"default:0" json:"is_default"`
}

func (DishSpec) TableName() string { return "dish_spec" }

// DishExtra 菜品加料
type DishExtra struct {
	ID        int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	DishID    int64   `gorm:"not null;index" json:"dish_id"`
	Name      string  `gorm:"size:50;not null" json:"name"`
	PriceDiff float64 `gorm:"type:decimal(10,2);default:0" json:"price_diff"`
}

func (DishExtra) TableName() string { return "dish_extra" }

// ComboItem 套餐关联
type ComboItem struct {
	ID       int64 `gorm:"primaryKey;autoIncrement" json:"id"`
	ComboID  int64 `gorm:"not null;index" json:"combo_id"`
	DishID   int64 `gorm:"not null" json:"dish_id"`
	Quantity int   `gorm:"default:1" json:"quantity"`

	Dish *Dish `gorm:"foreignKey:DishID" json:"dish,omitempty"`
}

func (ComboItem) TableName() string { return "combo_item" }
