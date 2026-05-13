package platform

import (
	"mode-v2/common/platform"
	"mode-v2/service/order/internal/platform/alipay"
	"mode-v2/service/order/internal/platform/douyin"
	"mode-v2/service/order/internal/platform/eleme"
	"mode-v2/service/order/internal/platform/jd"
	"mode-v2/service/order/internal/platform/kuaishou"
	"mode-v2/service/order/internal/platform/meituan"
)

func init() {
	platform.RegisterAdapter(meituan.New())
	platform.RegisterAdapter(eleme.New())
	platform.RegisterAdapter(douyin.New())
	platform.RegisterAdapter(jd.New())
	platform.RegisterAdapter(kuaishou.New())
	platform.RegisterAdapter(alipay.New())
}
