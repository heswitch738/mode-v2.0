package constants

// 外卖平台常量
const (
	PlatformSelf     int8 = 0 // 自有平台
	PlatformMeituan  int8 = 1 // 美团
	PlatformEleme    int8 = 2 // 饿了么
	PlatformDouyin   int8 = 3 // 抖音外卖
	PlatformJD       int8 = 4 // 京东外卖
	PlatformKuaishou int8 = 5 // 快手外卖
	PlatformAlipay   int8 = 6 // 支付宝口碑
)

var platformNames = map[int8]string{
	PlatformSelf:     "自有平台",
	PlatformMeituan:  "美团",
	PlatformEleme:    "饿了么",
	PlatformDouyin:   "抖音外卖",
	PlatformJD:       "京东外卖",
	PlatformKuaishou: "快手外卖",
	PlatformAlipay:   "支付宝口碑",
}

// IsValidPlatform 校验平台ID是否有效
func IsValidPlatform(id int8) bool {
	_, ok := platformNames[id]
	return ok
}

// PlatformName 返回平台名称
func PlatformName(id int8) string {
	if name, ok := platformNames[id]; ok {
		return name
	}
	return "未知平台"
}
