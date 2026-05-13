package meituan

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

func (a *Adapter) PlatformID() int8 { return constants.PlatformMeituan }
func (a *Adapter) Name() string     { return "美团" }
func (a *Adapter) SetConfig(config *platform.PlatformConfig) { a.config = config }

type meituanOrder struct {
	OrderID    string `json:"order_id"`
	DaySeq     int    `json:"day_seq"`
	Status     int    `json:"status"`
	TotalPrice int    `json:"total_price"` // 分
	Remark     string `json:"remark"`
	Foods      []struct {
		FoodName  string `json:"food_name"`
		FoodNum   int    `json:"food_num"`
		Price     int    `json:"price"` // 分
		UnitPrice int    `json:"unit_price"`
		Spec      string `json:"spec"`
	} `json:"foods"`
}

func (a *Adapter) ParseOrder(data []byte) (*platform.PlatformOrder, error) {
	var raw meituanOrder
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("meituan: parse order failed: %w", err)
	}

	order := &platform.PlatformOrder{
		PlatformOrderNo: raw.OrderID,
		OrderType:       2, // 外卖
		Remark:          raw.Remark,
		TotalAmount:     float64(raw.TotalPrice) / 100,
		PlatformData:    data,
	}

	for _, f := range raw.Foods {
		price := float64(f.UnitPrice) / 100
		if price == 0 {
			price = float64(f.Price) / 100
		}
		order.Items = append(order.Items, platform.PlatformOrderItem{
			DishName:  f.FoodName,
			Quantity:  f.FoodNum,
			UnitPrice: price,
			SpecName:  f.Spec,
		})
	}

	return order, nil
}

func (a *Adapter) AckOrder(platformOrderNo string) error {
	// TODO: 调用美团接单 API
	log.Printf("[meituan] AckOrder: %s", platformOrderNo)
	return nil
}

func (a *Adapter) UpdateOrderStatus(platformOrderNo string, status int8) error {
	// TODO: 调用美团状态同步 API
	log.Printf("[meituan] UpdateOrderStatus: %s -> %d", platformOrderNo, status)
	return nil
}
