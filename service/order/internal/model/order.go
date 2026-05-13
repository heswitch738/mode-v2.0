package model

import (
	"time"

	"mode-v2/common/constants"
)

// Order 订单
type Order struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderNo         string    `gorm:"size:32;uniqueIndex;not null" json:"order_no"`
	ShopID          int64     `gorm:"not null;index" json:"shop_id"`
	MemberID        int64     `gorm:"default:0;index" json:"member_id"`
	OrderType       int8      `gorm:"not null" json:"order_type"` // 1堂食 2外卖 3自提
	Platform        int8      `gorm:"default:0" json:"platform"`  // 见 constants.Platform* 常量
	PlatformOrderNo string    `gorm:"size:64;default:''" json:"platform_order_no"`
	TableNo         string    `gorm:"size:20;default:''" json:"table_no"`
	QueueNo         string    `gorm:"size:20;default:''" json:"queue_no"`
	PeopleCount     int       `gorm:"default:1" json:"people_count"`
	Status          int8      `gorm:"default:0" json:"status"` // 0待确认 1已确认 2制作中 3已出餐 4已完成 5已取消
	TotalAmount     float64   `gorm:"type:decimal(10,2);not null" json:"total_amount"`
	DiscountAmount  float64   `gorm:"type:decimal(10,2);default:0" json:"discount_amount"`
	PayAmount       float64   `gorm:"type:decimal(10,2);not null" json:"pay_amount"`
	PayStatus       int8      `gorm:"default:0" json:"pay_status"` // 0未支付 1已支付 2已退款
	PayChannel      string    `gorm:"size:20;default:''" json:"pay_channel"`
	PayTime         *time.Time `json:"pay_time"`
	Remark          string    `gorm:"type:text" json:"remark"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Items []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

func (Order) TableName() string { return "order" }

// PlatformName 返回平台名称
func (o *Order) PlatformName() string {
	return constants.PlatformName(o.Platform)
}

// OrderItem 订单项
type OrderItem struct {
	ID        int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID   int64   `gorm:"not null;index" json:"order_id"`
	DishID    int64   `gorm:"not null" json:"dish_id"`
	DishName  string  `gorm:"size:100;not null" json:"dish_name"`
	DishImage string  `gorm:"size:500;default:''" json:"dish_image"`
	SpecName  string  `gorm:"size:50;default:''" json:"spec_name"`
	Extras    string  `gorm:"type:json" json:"extras"`
	Quantity  int     `gorm:"not null" json:"quantity"`
	UnitPrice float64 `gorm:"type:decimal(10,2);not null" json:"unit_price"`
	Subtotal  float64 `gorm:"type:decimal(10,2);not null" json:"subtotal"`
	Remark    string  `gorm:"size:200;default:''" json:"remark"`
}

func (OrderItem) TableName() string { return "order_item" }

// TableInfo 桌台
type TableInfo struct {
	ID             int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID         int64     `gorm:"not null;default:1;uniqueIndex:uk_shop_table" json:"shop_id"`
	TableNo        string    `gorm:"size:20;not null;uniqueIndex:uk_shop_table" json:"table_no"`
	Capacity       int       `gorm:"default:4" json:"capacity"`
	Status         int8      `gorm:"default:0" json:"status"` // 0空闲 1用餐中 2已预订
	CurrentOrderID *int64    `json:"current_order_id"`
	Area           string    `gorm:"size:50;default:'大厅'" json:"area"`
	QRCode         string    `gorm:"size:500;default:''" json:"qr_code"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (TableInfo) TableName() string { return "table_info" }

// QueueRecord 排队记录
type QueueRecord struct {
	ID          int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID      int64      `gorm:"not null;default:1;index" json:"shop_id"`
	QueueNo     string     `gorm:"size:20;not null" json:"queue_no"`
	Phone       string     `gorm:"size:20;default:''" json:"phone"`
	PeopleCount int        `gorm:"default:1" json:"people_count"`
	Status      int8       `gorm:"default:0" json:"status"` // 0等待 1已叫号 2已就座 3已取消
	CalledAt    *time.Time `json:"called_at"`
	SeatedAt    *time.Time `json:"seated_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (QueueRecord) TableName() string { return "queue_record" }

// OrderLog 订单操作日志
type OrderLog struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID   int64     `gorm:"not null;index" json:"order_id"`
	OrderNo   string    `gorm:"size:32;not null" json:"order_no"`
	Action    string    `gorm:"size:30;not null" json:"action"`     // created/paid/confirmed/cooking/ready/completed/cancelled
	FromState string    `gorm:"size:20;default:''" json:"from_state"`
	ToState   string    `gorm:"size:20;default:''" json:"to_state"`
	Operator  string    `gorm:"size:50;default:''" json:"operator"` // 操作人
	Remark    string    `gorm:"size:200;default:''" json:"remark"`
	CreatedAt time.Time `json:"created_at"`
}

func (OrderLog) TableName() string { return "order_log" }

// OrderStatus 订单状态常量
const (
	OrderStatusPending   int8 = 0 // 待确认
	OrderStatusConfirmed int8 = 1 // 已确认
	OrderStatusCooking   int8 = 2 // 制作中
	OrderStatusReady     int8 = 3 // 已出餐
	OrderStatusCompleted int8 = 4 // 已完成
	OrderStatusCancelled int8 = 5 // 已取消
)

// PayStatus 支付状态常量
const (
	PayStatusUnpaid  int8 = 0 // 未支付
	PayStatusPaid    int8 = 1 // 已支付
	PayStatusRefund  int8 = 2 // 已退款
)

// TableStatus 桌台状态常量
const (
	TableStatusFree     int8 = 0 // 空闲
	TableStatusDining   int8 = 1 // 用餐中
	TableStatusReserved int8 = 2 // 已预订
)
