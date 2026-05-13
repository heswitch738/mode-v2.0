package logic

import (
	"time"

	"mode-v2/service/data/internal/svc"
)

type DataLogic struct {
	svc *svc.ServiceContext
}

func NewDataLogic(svc *svc.ServiceContext) *DataLogic {
	return &DataLogic{svc: svc}
}

// getStartTime 根据 period 计算起始时间
func getStartTime(period string) time.Time {
	now := time.Now()
	switch period {
	case "week":
		return now.AddDate(0, 0, -7)
	case "month":
		return now.AddDate(0, 0, -30)
	default: // "today"
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	}
}

// GetOverview 获取经营概览
func (l *DataLogic) GetOverview(shopID int64, period string) (map[string]interface{}, error) {
	startTime := getStartTime(period)

	var result struct {
		TotalRevenue float64
		OrderCount   int64
	}
	err := l.svc.DB.Raw(`
		SELECT COALESCE(SUM(total_amount), 0) AS total_revenue, COUNT(*) AS order_count
		FROM `+"`order`"+`
		WHERE shop_id = ? AND status != 5 AND created_at >= ?
	`, shopID, startTime).Scan(&result).Error
	if err != nil {
		return nil, err
	}

	avgOrderValue := float64(0)
	if result.OrderCount > 0 {
		avgOrderValue = result.TotalRevenue / float64(result.OrderCount)
	}

	var completedCount int64
	err = l.svc.DB.Raw(`
		SELECT COUNT(*) FROM `+"`order`"+`
		WHERE shop_id = ? AND status = 4 AND created_at >= ?
	`, shopID, startTime).Scan(&completedCount).Error
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_revenue":   result.TotalRevenue,
		"order_count":     result.OrderCount,
		"avg_order_value": avgOrderValue,
		"completed_count": completedCount,
		"period":          period,
	}, nil
}

// GetRevenueTrend 获取营收趋势
func (l *DataLogic) GetRevenueTrend(shopID int64, period string, days int) ([]map[string]interface{}, error) {
	if days <= 0 {
		days = 7
	}

	var results []struct {
		Date        string  `json:"date"`
		TotalAmount float64 `json:"total_amount"`
		OrderCount  int64   `json:"order_count"`
	}
	err := l.svc.DB.Raw(`
		SELECT DATE(created_at) AS date, SUM(total_amount) AS total_amount, COUNT(*) AS order_count
		FROM `+"`order`"+`
		WHERE shop_id = ? AND status != 5
		GROUP BY DATE(created_at)
		ORDER BY date DESC
		LIMIT ?
	`, shopID, days).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	var list []map[string]interface{}
	for _, r := range results {
		list = append(list, map[string]interface{}{
			"date":         r.Date,
			"total_amount": r.TotalAmount,
			"order_count":  r.OrderCount,
		})
	}
	return list, nil
}

// GetDishRanking 获取菜品排行
func (l *DataLogic) GetDishRanking(shopID int64, period string, limit int) ([]map[string]interface{}, error) {
	if limit <= 0 {
		limit = 10
	}

	startTime := getStartTime(period)

	var results []struct {
		DishID   int64   `json:"dish_id"`
		DishName string  `json:"dish_name"`
		Quantity int     `json:"quantity"`
		Revenue  float64 `json:"revenue"`
	}
	err := l.svc.DB.Raw(`
		SELECT oi.dish_id, oi.dish_name, SUM(oi.quantity) AS quantity, SUM(oi.subtotal) AS revenue
		FROM order_item oi
		JOIN `+"`order`"+` o ON o.id = oi.order_id
		WHERE o.shop_id = ? AND o.status = 4 AND o.created_at >= ?
		GROUP BY oi.dish_id, oi.dish_name
		ORDER BY quantity DESC
		LIMIT ?
	`, shopID, startTime, limit).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	var list []map[string]interface{}
	for _, r := range results {
		list = append(list, map[string]interface{}{
			"dish_id":   r.DishID,
			"dish_name": r.DishName,
			"quantity":  r.Quantity,
			"revenue":   r.Revenue,
		})
	}
	return list, nil
}

// GetCategoryBreakdown 获取分类统计
func (l *DataLogic) GetCategoryBreakdown(shopID int64, period string) ([]map[string]interface{}, error) {
	startTime := getStartTime(period)

	var results []struct {
		CategoryID   int64   `json:"category_id"`
		CategoryName string  `json:"category_name"`
		Quantity     int     `json:"quantity"`
		Revenue      float64 `json:"revenue"`
	}
	err := l.svc.DB.Raw(`
		SELECT c.id AS category_id, c.name AS category_name, SUM(oi.quantity) AS quantity, SUM(oi.subtotal) AS revenue
		FROM order_item oi
		JOIN `+"`order`"+` o ON o.id = oi.order_id
		JOIN dish d ON d.id = oi.dish_id
		JOIN category c ON c.id = d.category_id
		WHERE o.shop_id = ? AND o.status = 4 AND o.created_at >= ?
		GROUP BY c.id, c.name
		ORDER BY revenue DESC
	`, shopID, startTime).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	var list []map[string]interface{}
	for _, r := range results {
		list = append(list, map[string]interface{}{
			"category_id":   r.CategoryID,
			"category_name": r.CategoryName,
			"quantity":      r.Quantity,
			"revenue":       r.Revenue,
		})
	}
	return list, nil
}

// GetOrderTypeBreakdown 获取订单类型分布
func (l *DataLogic) GetOrderTypeBreakdown(shopID int64, period string) ([]map[string]interface{}, error) {
	startTime := getStartTime(period)

	type TypeRow struct {
		OrderType int8
		Count     int
	}
	var rows []TypeRow
	err := l.svc.DB.Raw(`
		SELECT order_type, COUNT(*) AS count
		FROM `+"`order`"+`
		WHERE shop_id = ? AND status NOT IN (0, 5) AND created_at >= ?
		GROUP BY order_type
	`, shopID, startTime).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	typeMap := map[int8]string{1: "堂食", 2: "外卖", 3: "自提"}
	countMap := map[int8]int{1: 0, 2: 0, 3: 0}
	for _, r := range rows {
		countMap[r.OrderType] = r.Count
	}

	list := make([]map[string]interface{}, 0, 3)
	for _, t := range []int8{1, 2, 3} {
		list = append(list, map[string]interface{}{
			"type":  t,
			"name":  typeMap[t],
			"count": countMap[t],
		})
	}
	return list, nil
}
