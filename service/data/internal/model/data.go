package model

// DailyRevenue 每日营收
type DailyRevenue struct {
	Date        string  `json:"date"`
	TotalAmount float64 `json:"total_amount"`
	OrderCount  int64   `json:"order_count"`
}

// DishRanking 菜品排行
type DishRanking struct {
	DishID   int64   `json:"dish_id"`
	DishName string  `json:"dish_name"`
	Quantity int     `json:"quantity"`
	Revenue  float64 `json:"revenue"`
}

// CategoryBreakdown 分类统计
type CategoryBreakdown struct {
	CategoryID   int64   `json:"category_id"`
	CategoryName string  `json:"category_name"`
	Quantity     int     `json:"quantity"`
	Revenue      float64 `json:"revenue"`
}
