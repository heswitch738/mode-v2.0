package constants

// 支付渠道常量
const (
	PayChannelCash     = "cash"        // 现金
	PayChannelWechat   = "wechat"      // 微信支付
	PayChannelAlipay   = "alipay"      // 支付宝
	PayChannelUnionPay = "unionpay"    // 银联
	PayChannelMeituan  = "meituan_pay" // 美团支付
	PayChannelDouyin   = "douyin_pay"  // 抖音支付
	PayChannelJD       = "jd_pay"      // 京东支付
	PayChannelApple    = "apple_pay"   // Apple Pay
)

var payChannelNames = map[string]string{
	PayChannelCash:     "现金",
	PayChannelWechat:   "微信支付",
	PayChannelAlipay:   "支付宝",
	PayChannelUnionPay: "银联",
	PayChannelMeituan:  "美团支付",
	PayChannelDouyin:   "抖音支付",
	PayChannelJD:       "京东支付",
	PayChannelApple:    "Apple Pay",
}

// IsValidPayChannel 校验支付渠道是否有效
func IsValidPayChannel(ch string) bool {
	_, ok := payChannelNames[ch]
	return ok
}

// PayChannelName 返回支付渠道名称
func PayChannelName(ch string) string {
	if name, ok := payChannelNames[ch]; ok {
		return name
	}
	return "未知渠道"
}

// AllPayChannels 返回所有支付渠道列表
func AllPayChannels() []string {
	channels := make([]string, 0, len(payChannelNames))
	for ch := range payChannelNames {
		channels = append(channels, ch)
	}
	return channels
}
