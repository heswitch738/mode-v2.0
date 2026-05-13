package douyin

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

func (a *Adapter) PlatformID() int8 { return constants.PlatformDouyin }
func (a *Adapter) Name() string     { return "抖音外卖" }
func (a *Adapter) SetConfig(config *platform.PlatformConfig) { a.config = config }

type douyinOrder struct {
	OrderID    string `json:"order_id"`
	OrderSubID string `json:"order_sub_id"`
	Status     int    `json:"status"`
	TotalPrice int64  `json:"total_price"` // 分
	Remark     string `json:"remark"`
	Items      []struct {
		Name      string `json:"name"`
		Count     int    `json:"count"`
		Price     int64  `json:"price"` // 分
		Spec      string `json:"spec"`
	} `json:"foods"`
}

func (a *Adapter) ParseOrder(data []byte) (*platform.PlatformOrder, error) {
	var raw douyinOrder
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("douyin: parse order failed: %w", err)
	}

	orderNo := raw.OrderID
	if orderNo == "" {
		orderNo = raw.OrderSubID
	}

	order := &platform.PlatformOrder{
		PlatformOrderNo: orderNo,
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
	log.Printf("[douyin] AckOrder: %s", platformOrderNo)
	return nil
}

func (a *Adapter) UpdateOrderStatus(platformOrderNo string, status int8) error {
	log.Printf("[douyin] UpdateOrderStatus: %s -> %d", platformOrderNo, status)
	return nil
}
