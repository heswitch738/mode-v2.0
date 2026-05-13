package model

import "time"

// Ingredient 原料
type Ingredient struct {
	ID       int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID   int64     `gorm:"not null;default:1;index" json:"shop_id"`
	Name     string    `gorm:"size:100;not null" json:"name"`
	Unit     string    `gorm:"size:20;not null" json:"unit"`
	Category string    `gorm:"size:50;default:''" json:"category"`
	Status   int8      `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Ingredient) TableName() string { return "ingredient" }

// Stock 库存
type Stock struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID       int64     `gorm:"not null;default:1;uniqueIndex:uk_shop_ingredient" json:"shop_id"`
	IngredientID int64     `gorm:"not null;uniqueIndex:uk_shop_ingredient" json:"ingredient_id"`
	Quantity     float64   `gorm:"type:decimal(10,2);not null;default:0" json:"quantity"`
	WarningLine  float64   `gorm:"type:decimal(10,2);default:0" json:"warning_line"`
	CostPrice    float64   `gorm:"type:decimal(10,2);default:0" json:"cost_price"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Ingredient *Ingredient `gorm:"foreignKey:IngredientID" json:"ingredient,omitempty"`
}

func (Stock) TableName() string { return "stock" }

// DishIngredient 菜品原料关联（BOM）
type DishIngredient struct {
	ID           int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	DishID       int64   `gorm:"not null;index" json:"dish_id"`
	IngredientID int64   `gorm:"not null;index" json:"ingredient_id"`
	Quantity     float64 `gorm:"type:decimal(10,4);not null" json:"quantity"` // 单份用量

	Ingredient *Ingredient `gorm:"foreignKey:IngredientID" json:"ingredient,omitempty"`
}

func (DishIngredient) TableName() string { return "dish_ingredient" }

// StockLog 库存流水
type StockLog struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID       int64     `gorm:"not null;default:1;index" json:"shop_id"`
	IngredientID int64     `gorm:"not null;index" json:"ingredient_id"`
	ChangeQty    float64   `gorm:"type:decimal(10,2);not null" json:"change_qty"`
	BeforeQty    float64   `gorm:"type:decimal(10,2);not null" json:"before_qty"`
	AfterQty     float64   `gorm:"type:decimal(10,2);not null" json:"after_qty"`
	CostPrice    float64   `gorm:"type:decimal(10,2);default:0" json:"cost_price"` // 当期单价
	Type         int8      `gorm:"not null" json:"type"`                           // 1入库 2订单扣减 3盘点调整 4损耗
	Reason       string    `gorm:"size:200;default:''" json:"reason"`
	RefID        *int64    `json:"ref_id"`
	Operator     string    `gorm:"size:50;default:''" json:"operator"`
	CreatedAt    time.Time `json:"created_at"`

	Ingredient *Ingredient `gorm:"foreignKey:IngredientID" json:"ingredient,omitempty"`
}

func (StockLog) TableName() string { return "stock_log" }

// PurchaseOrder 采购单
type PurchaseOrder struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID      int64     `gorm:"not null;default:1;index" json:"shop_id"`
	OrderNo     string    `gorm:"size:32;uniqueIndex;not null" json:"order_no"`
	Supplier    string    `gorm:"size:100;default:''" json:"supplier"`
	Status      int8      `gorm:"default:0" json:"status"` // 0待审核 1已审核 2已入库 3已取消
	TotalAmount float64   `gorm:"type:decimal(10,2);default:0" json:"total_amount"`
	Remark      string    `gorm:"type:text" json:"remark"`
	Operator    string    `gorm:"size:50;default:''" json:"operator"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Items []PurchaseOrderItem `gorm:"foreignKey:PurchaseOrderID" json:"items,omitempty"`
}

func (PurchaseOrder) TableName() string { return "purchase_order" }

// PurchaseOrderItem 采购单明细
type PurchaseOrderItem struct {
	ID             int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	PurchaseOrderID int64  `gorm:"not null;index" json:"purchase_order_id"`
	IngredientID   int64   `gorm:"not null" json:"ingredient_id"`
	Quantity       float64 `gorm:"type:decimal(10,2);not null" json:"quantity"`
	UnitPrice      float64 `gorm:"type:decimal(10,2);not null" json:"unit_price"`
	Subtotal       float64 `gorm:"type:decimal(10,2);not null" json:"subtotal"`

	Ingredient *Ingredient `gorm:"foreignKey:IngredientID" json:"ingredient,omitempty"`
}

func (PurchaseOrderItem) TableName() string { return "purchase_order_item" }

// Expense 支出记录（与 finance 表结构一致，用于自动记账）
type Expense struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID      int64     `gorm:"not null;index" json:"shop_id"`
	Category    string    `gorm:"size:50;not null" json:"category"`
	Amount      float64   `gorm:"type:decimal(10,2);not null" json:"amount"`
	Description string    `gorm:"size:200" json:"description"`
	ExpenseDate string    `gorm:"size:10;not null;index" json:"expense_date"`
	CreatedBy   int64     `gorm:"default:0" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Expense) TableName() string { return "expense" }

// 库存变动类型常量
const (
	StockTypeIn      int8 = 1 // 入库
	StockTypeOrder   int8 = 2 // 订单扣减
	StockTypeAdjust  int8 = 3 // 盘点调整
	StockTypeLoss    int8 = 4 // 损耗
)
