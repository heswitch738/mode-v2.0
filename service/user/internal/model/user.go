package model

import (
	"time"
)

// ShopSetting 门店设置
type ShopSetting struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID    int64     `gorm:"not null;default:1;uniqueIndex:uk_shop_key" json:"shop_id"`
	Key       string    `gorm:"size:50;not null;uniqueIndex:uk_shop_key" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ShopSetting) TableName() string { return "shop_setting" }

// User 用户
type User struct {
	ID          int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID      int64      `gorm:"not null;default:1;index" json:"shop_id"`
	Username    string     `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Password    string     `gorm:"size:200;not null" json:"-"`
	RealName    string     `gorm:"size:50;default:''" json:"real_name"`
	Phone       string     `gorm:"size:20;default:''" json:"phone"`
	Role        string     `gorm:"size:20;not null;default:waiter;index" json:"role"`
	Status      int8       `gorm:"default:1" json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (User) TableName() string { return "user" }

// RolePermission 角色权限
type RolePermission struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID    int64     `gorm:"not null;default:1" json:"shop_id"`
	Role      string    `gorm:"size:20;not null" json:"role"`
	MenuPath  string    `gorm:"size:100;not null" json:"menu_path"`
	CreatedAt time.Time `json:"created_at"`
}

func (RolePermission) TableName() string { return "role_permissions" }

// Attendance 员工考勤
type Attendance struct {
	ID         int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID     int64      `gorm:"not null;default:1;index" json:"shop_id"`
	UserID     int64      `gorm:"not null;index" json:"user_id"`
	Date       string     `gorm:"size:10;not null;index" json:"date"`       // 2006-01-02
	ClockIn    *time.Time `json:"clock_in"`
	ClockOut   *time.Time `json:"clock_out"`
	Status     int8       `gorm:"default:0" json:"status"`                  // 0正常 1迟到 2早退 3缺勤 4请假
	Remark     string     `gorm:"size:200;default:''" json:"remark"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Attendance) TableName() string { return "attendance" }
