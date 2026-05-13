package platform

import "fmt"

// PlatformConfig 平台配置
type PlatformConfig struct {
	Platform    int8   `json:"platform"`
	AppKey      string `json:"app_key"`
	AppSecret   string `json:"app_secret"`
	ShopID      string `json:"shop_id"`
	CallbackURL string `json:"callback_url"`
	Status      int    `json:"status"`
}

// PlatformOrder 平台订单统一中间态
type PlatformOrder struct {
	PlatformOrderNo string            // 平台订单号
	OrderType       int8              // 1堂食 2外卖 3自提
	TableNo         string            // 桌号
	PeopleCount     int               // 用餐人数
	Remark          string            // 备覆
	Items           []PlatformOrderItem // 订单项
	TotalAmount     float64           // 订单总额
	PlatformData    []byte            // 平台原始数据，用于日志/排查
}

// PlatformOrderItem 平台订单项
type PlatformOrderItem struct {
	DishName  string  // 菜品名称（平台侧）
	DishID    int64   // 映射到系统菜品ID
	Quantity  int     // 数量
	UnitPrice float64 // 单价
	SpecName  string  // 规格
	Remark    string  // 备注
}

// PlatformAdapter 外卖平台适配器接口
type PlatformAdapter interface {
	// PlatformID 返回平台ID
	PlatformID() int8
	// Name 返回平台名称
	Name() string
	// SetConfig 设置平台配置
	SetConfig(config *PlatformConfig)
	// ParseOrder 将平台回调数据解析为统一订单格式
	ParseOrder(data []byte) (*PlatformOrder, error)
	// AckOrder 向平台确认接单
	AckOrder(platformOrderNo string) error
	// UpdateOrderStatus 向平台同步订单状态
	UpdateOrderStatus(platformOrderNo string, status int8) error
}

var adapters = map[int8]PlatformAdapter{}

// RegisterAdapter 注册平台适配器
func RegisterAdapter(adapter PlatformAdapter) {
	id := adapter.PlatformID()
	if _, exists := adapters[id]; exists {
		panic(fmt.Sprintf("platform adapter %d already registered", id))
	}
	adapters[id] = adapter
}

// GetAdapter 获取平台适配器
func GetAdapter(platformID int8) (PlatformAdapter, bool) {
	adapter, ok := adapters[platformID]
	return adapter, ok
}

// GetAllAdapters 获取所有已注册的适配器
func GetAllAdapters() map[int8]PlatformAdapter {
	result := make(map[int8]PlatformAdapter, len(adapters))
	for k, v := range adapters {
		result[k] = v
	}
	return result
}
