package kuaishou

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

func (a *Adapter) PlatformID() int8 { return constants.PlatformKuaishou }
func (a *Adapter) Name() string     { return "快手外卖" }
func (a *Adapter) SetConfig(config *platform.PlatformConfig) { a.config = config }

type kuaishouOrder struct {
	OrderID    string `json:"order_id"`
	Status     int    `json:"status"`
	TotalPrice int64  `json:"total_amount"` // 分
	Remark     string `json:"remark"`
	Items      []struct {
		Name      string `json:"name"`
		Count     int    `json:"count"`
		Price     int64  `json:"price"` // 分
		Spec      string `json:"spec_name"`
	} `json:"items"`
}

func (a *Adapter) ParseOrder(data []byte) (*platform.PlatformOrder, error) {
	var raw kuaishouOrder
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("kuaishou: parse order failed: %w", err)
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
			DishName:  item.Name,
			Quantity:  item.Count,
			UnitPrice: float64(item.Price) / 100,
			SpecName:  item.Spec,
		})
	}

	return order, nil
}

func (a *Adapter) AckOrder(platformOrderNo string) error {
	log.Printf("[kuaishou] AckOrder: %s", platformOrderNo)
	return nil
}

func (a *Adapter) UpdateOrderStatus(platformOrderNo string, status int8) error {
	log.Printf("[kuaishou] UpdateOrderStatus: %s -> %d", platformOrderNo, status)
	return nil
}
