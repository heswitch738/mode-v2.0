package jd

import (
	"encoding/json"
	"fmt"
	"log"

	"mode-v2/common/constants"
	"mode-v2/common/platform"
)

type Adapter struct {
	config *platform.PlatformConfig
}

func New() *Adapter { return &Adapter{} }

func (a *Adapter) PlatformID() int8 { return constants.PlatformJD }
func (a *Adapter) Name() string     { return "京东外卖" }
func (a *Adapter) SetConfig(config *platform.PlatformConfig) { a.config = config }

type jdOrder struct {
	OrderID    string `json:"orderId"`
	Status     int    `json:"status"`
	TotalPrice int64  `json:"totalPayPrice"` // 分
	Remark     string `json:"orderRemark"`
	Items      []struct {
		SkuName   string `json:"skuName"`
		Quantity  int    `json:"quantity"`
		Price     int64  `json:"price"` // 分
		Spec      string `json:"specName"`
	} `json:"itemList"`
}

func (a *Adapter) ParseOrder(data []byte) (*platform.PlatformOrder, error) {
	var raw jdOrder
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("jd: parse order failed: %w", err)
	}

	order := &platform.PlatformOrder{
		PlatformOrderNo: raw.OrderID,
		OrderType:       2,
		Remark:          raw.Remark,
		TotalAmount:     float64(raw.TotalPrice) / 100,
		PlatformData:    data,
	}

	for _, item := range raw.Items {
		order.Items = append(order.Items, platform.PlatformOrderItem{
			DishName:  item.SkuName,
			Quantity:  item.Quantity,
			UnitPrice: float64(item.Price) / 100,
			SpecName:  item.Spec,
		})
	}

	return order, nil
}

func (a *Adapter) AckOrder(platformOrderNo string) error {
	log.Printf("[jd] AckOrder: %s", platformOrderNo)
	return nil
}

func (a *Adapter) UpdateOrderStatus(platformOrderNo string, status int8) error {
	log.Printf("[jd] UpdateOrderStatus: %s -> %d", platformOrderNo, status)
	return nil
}
