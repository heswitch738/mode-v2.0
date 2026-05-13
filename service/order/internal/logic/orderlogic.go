package logic

import (
	"encoding/json"
	"fmt"
	"time"

	"mode-v2/common/constants"
	"mode-v2/common/platform"
	"mode-v2/service/order/internal/model"
	"mode-v2/service/order/internal/svc"

	"gorm.io/gorm"
)

type OrderLogic struct {
	svc *svc.ServiceContext
}

func NewOrderLogic(svc *svc.ServiceContext) *OrderLogic {
	return &OrderLogic{svc: svc}
}

// CreateOrderReq 创建订单请求
type CreateOrderReq struct {
	OrderType   int8              `json:"order_type"` // 1堂食 2外卖 3自提
	Platform    int8              `json:"platform"`   // 见 constants.Platform* 常量
	TableNo     string            `json:"table_no"`
	PeopleCount int               `json:"people_count"`
	Remark      string            `json:"remark"`
	Items       []CreateOrderItem `json:"items"`
	Operator    string            `json:"-"` // 操作人，从header注入
}

type CreateOrderItem struct {
	DishID    int64   `json:"dish_id"`
	DishName  string  `json:"dish_name"`
	DishImage string  `json:"dish_image"`
	SpecName  string  `json:"spec_name"`
	Extras    string  `json:"extras"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

// CreateOrder 创建订单
func (l *OrderLogic) CreateOrder(shopID int64, memberID int64, req *CreateOrderReq) (*model.Order, error) {
	if !constants.IsValidPlatform(req.Platform) {
		return nil, fmt.Errorf("invalid platform: %d", req.Platform)
	}

	orderNo := generateOrderNo(shopID)

	var totalAmount float64
	var items []model.OrderItem
	for _, item := range req.Items {
		subtotal := item.UnitPrice * float64(item.Quantity)
		totalAmount += subtotal
		extras := item.Extras
		if extras == "" {
			extras = "{}"
		}
		items = append(items, model.OrderItem{
			DishID:    item.DishID,
			DishName:  item.DishName,
			DishImage: item.DishImage,
			SpecName:  item.SpecName,
			Extras:    extras,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			Subtotal:  subtotal,
		})
	}

	order := &model.Order{
		OrderNo:     orderNo,
		ShopID:      shopID,
		MemberID:    memberID,
		OrderType:   req.OrderType,
		Platform:    req.Platform,
		TableNo:     req.TableNo,
		PeopleCount: req.PeopleCount,
		Status:      model.OrderStatusPending,
		TotalAmount: totalAmount,
		PayAmount:   totalAmount,
		PayStatus:   model.PayStatusUnpaid,
		Remark:      req.Remark,
	}

	err := l.svc.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		for i := range items {
			items[i].OrderID = order.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}

		// 如果是堂食，更新桌台状态
		if req.OrderType == 1 && req.TableNo != "" {
			result := tx.Model(&model.TableInfo{}).
				Where("shop_id = ? AND table_no = ? AND status = ?", shopID, req.TableNo, model.TableStatusFree).
				Updates(map[string]interface{}{
					"status":           model.TableStatusDining,
					"current_order_id": order.ID,
				})
			if result.RowsAffected == 0 {
				return fmt.Errorf("table %s is not available", req.TableNo)
			}
		}

		// 写入订单创建日志
		if err := tx.Create(&model.OrderLog{
			OrderID:   order.ID,
			OrderNo:   orderNo,
			Action:    "created",
			ToState:   "pending",
			Operator:  req.Operator,
			Remark:    "订单创建",
		}).Error; err != nil {
			return err
		}

		return nil
	})

	order.Items = items

	// 下单成功后自动扣减库存
	if err == nil {
		if deductErr := deductStockByDB(l.svc.DB, shopID, order.ID, req.Items); deductErr != nil {
			fmt.Printf("[inventory] deduct failed for order %d: %v\n", order.ID, deductErr)
		}
	}

	return order, err
}

// dishIngredient BOM 结构
type dishIngredient struct {
	DishID       int64   `gorm:"column:dish_id"`
	IngredientID int64   `gorm:"column:ingredient_id"`
	Quantity     float64 `gorm:"column:quantity"`
}

func (dishIngredient) TableName() string { return "dish_ingredient" }

// deductStockByOrder 直接通过数据库扣减库存
func deductStockByDB(db *gorm.DB, shopID, orderID int64, items []CreateOrderItem) error {
	for _, item := range items {
		var boms []dishIngredient
		if err := db.Where("dish_id = ?", item.DishID).Find(&boms).Error; err != nil {
			return fmt.Errorf("query BOM for dish %d: %v", item.DishID, err)
		}
		if len(boms) == 0 {
			fmt.Printf("[inventory] no BOM for dish %d, skip\n", item.DishID)
			continue
		}

		for _, bom := range boms {
			deductQty := bom.Quantity * float64(item.Quantity)
			reason := fmt.Sprintf("订单扣减: 菜品%d x%d", item.DishID, item.Quantity)

			err := db.Transaction(func(tx *gorm.DB) error {
				// 查库存
				var stock struct {
					ID       int64   `gorm:"column:id"`
					Quantity float64 `gorm:"column:quantity"`
				}
				if err := tx.Table("stock").Where("shop_id = ? AND ingredient_id = ?", shopID, bom.IngredientID).First(&stock).Error; err != nil {
					return fmt.Errorf("stock not found for ingredient %d", bom.IngredientID)
				}
				if stock.Quantity < deductQty {
					return fmt.Errorf("insufficient stock: have %.2f, need %.2f", stock.Quantity, deductQty)
				}
				beforeQty := stock.Quantity
				afterQty := beforeQty - deductQty

				// 扣减库存
				if err := tx.Table("stock").Where("id = ?", stock.ID).Update("quantity", afterQty).Error; err != nil {
					return err
				}

				// 写入流水
				log := map[string]interface{}{
					"shop_id":        shopID,
					"ingredient_id":  bom.IngredientID,
					"change_qty":     -deductQty,
					"before_qty":     beforeQty,
					"after_qty":      afterQty,
					"cost_price":     0,
					"type":           2, // 订单扣减
					"reason":         reason,
					"ref_id":         orderID,
					"operator":       "system",
					"created_at":     time.Now(),
				}
				return tx.Table("stock_log").Create(log).Error
			})
			if err != nil {
				fmt.Printf("[inventory] deduct ingredient %d failed: %v\n", bom.IngredientID, err)
			}
		}
	}
	fmt.Printf("[inventory] deduct done for order %d\n", orderID)
	return nil
}

// shopSetting 用于读取 shop_setting 表
type shopSetting struct {
	ID     int64  `gorm:"primaryKey;autoIncrement;column:id"`
	ShopID int64  `gorm:"column:shop_id"`
	Key    string `gorm:"column:key"`
	Value  string `gorm:"column:value"`
}

func (shopSetting) TableName() string { return "shop_setting" }

// HandlePlatformCallback 处理外卖平台回调
func (l *OrderLogic) HandlePlatformCallback(shopID int64, platformID int8, data []byte) (*model.Order, error) {
	adapter, ok := platform.GetAdapter(platformID)
	if !ok {
		return nil, fmt.Errorf("unsupported platform: %d", platformID)
	}

	// 从 shop_setting 加载平台配置
	var platforms []platform.PlatformConfig
	var setting shopSetting
	if err := l.svc.DB.Where("shop_id = ? AND `key` = ?", shopID, "deliveryPlatforms").First(&setting).Error; err == nil {
		json.Unmarshal([]byte(setting.Value), &platforms)
	}
	for _, pc := range platforms {
		if pc.Platform == platformID {
			adapter.SetConfig(&pc)
			break
		}
	}

	po, err := adapter.ParseOrder(data)
	if err != nil {
		return nil, fmt.Errorf("parse platform order failed: %w", err)
	}

	// 防重复回调：检查平台订单号是否已存在
	var existing model.Order
	if err := l.svc.DB.Where("platform = ? AND platform_order_no = ?", platformID, po.PlatformOrderNo).First(&existing).Error; err == nil {
		return &existing, nil
	}

	// 转换为内部订单请求
	req := &CreateOrderReq{
		OrderType:   po.OrderType,
		Platform:    platformID,
		TableNo:     po.TableNo,
		PeopleCount: po.PeopleCount,
		Remark:      po.Remark,
		Operator:    "platform",
	}
	for _, item := range po.Items {
		req.Items = append(req.Items, CreateOrderItem{
			DishID:    item.DishID,
			DishName:  item.DishName,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			SpecName:  item.SpecName,
		})
	}

	order, err := l.CreateOrder(shopID, 0, req)
	if err != nil {
		return nil, err
	}

	// 更新平台订单号
	l.svc.DB.Model(order).Update("platform_order_no", po.PlatformOrderNo)

	// 确认接单
	if err := adapter.AckOrder(po.PlatformOrderNo); err != nil {
		// 仅记录日志，不影响订单创建
		l.svc.DB.Create(&model.OrderLog{
			OrderID:  order.ID,
			OrderNo:  order.OrderNo,
			Action:   "ack_failed",
			Operator: "platform",
			Remark:   fmt.Sprintf("接单确认失败: %v", err),
		})
	}

	return order, nil
}

// GetOrder 获取订单详情
func (l *OrderLogic) GetOrder(id int64) (*model.Order, error) {
	var order model.Order
	err := l.svc.DB.Preload("Items").First(&order, id).Error
	return &order, err
}

// GetOrderByNo 按订单号查询
func (l *OrderLogic) GetOrderByNo(orderNo string) (*model.Order, error) {
	var order model.Order
	err := l.svc.DB.Preload("Items").Where("order_no = ?", orderNo).First(&order).Error
	return &order, err
}

// ListOrders 订单列表
func (l *OrderLogic) ListOrders(shopID int64, memberID int64, status int8, orderType int8, page, pageSize int) ([]model.Order, int64, error) {
	var orders []model.Order
	var total int64

	query := l.svc.DB.Model(&model.Order{}).Where("shop_id = ?", shopID)
	if memberID > 0 {
		query = query.Where("member_id = ?", memberID)
	}
	if status >= 0 {
		query = query.Where("status = ?", status)
	}
	if orderType > 0 {
		query = query.Where("order_type = ?", orderType)
	}

	query.Count(&total)
	err := query.
		Preload("Items").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&orders).Error

	return orders, total, err
}

// UpdateOrderStatus 更新订单状态（状态机）
func (l *OrderLogic) UpdateOrderStatus(id int64, targetStatus int8, operator string) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		var order model.Order
		if err := tx.First(&order, id).Error; err != nil {
			return err
		}

		// 状态机校验
		if !isValidTransition(order.Status, targetStatus) {
			return fmt.Errorf("invalid status transition: %d -> %d", order.Status, targetStatus)
		}

		updates := map[string]interface{}{
			"status": targetStatus,
		}

		// 如果订单完成或取消，释放桌台
		if targetStatus == model.OrderStatusCompleted || targetStatus == model.OrderStatusCancelled {
			if order.TableNo != "" && order.OrderType == 1 {
				tx.Model(&model.TableInfo{}).
					Where("shop_id = ? AND table_no = ?", order.ShopID, order.TableNo).
					Updates(map[string]interface{}{
						"status":           model.TableStatusFree,
						"current_order_id": nil,
					})
			}
		}

		if err := tx.Model(&model.Order{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return err
		}

		// 写入状态变更日志
		actionMap := map[int8]string{
			model.OrderStatusConfirmed: "confirmed",
			model.OrderStatusCooking:   "cooking",
			model.OrderStatusReady:     "ready",
			model.OrderStatusCompleted: "completed",
			model.OrderStatusCancelled: "cancelled",
		}
		stateMap := map[int8]string{
			model.OrderStatusPending:   "pending",
			model.OrderStatusConfirmed: "confirmed",
			model.OrderStatusCooking:   "cooking",
			model.OrderStatusReady:     "ready",
			model.OrderStatusCompleted: "completed",
			model.OrderStatusCancelled: "cancelled",
		}
		return tx.Create(&model.OrderLog{
			OrderID:   order.ID,
			OrderNo:   order.OrderNo,
			Action:    actionMap[targetStatus],
			FromState: stateMap[order.Status],
			ToState:   stateMap[targetStatus],
			Operator:  operator,
			Remark:    fmt.Sprintf("%s -> %s", stateMap[order.Status], stateMap[targetStatus]),
		}).Error
	})
}

// PayOrder 订单支付
func (l *OrderLogic) PayOrder(id int64, payChannel string, operator string) error {
	now := time.Now()
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		var order model.Order
		if err := tx.First(&order, id).Error; err != nil {
			return err
		}

		if err := tx.Model(&model.Order{}).Where("id = ?", id).Updates(map[string]interface{}{
			"pay_status":  model.PayStatusPaid,
			"pay_channel": payChannel,
			"pay_time":    now,
			"status":      model.OrderStatusConfirmed,
		}).Error; err != nil {
			return err
		}

		// 写入支付日志
		return tx.Create(&model.OrderLog{
			OrderID:   order.ID,
			OrderNo:   order.OrderNo,
			Action:    "paid",
			FromState: "pending",
			ToState:   "confirmed",
			Operator:  operator,
			Remark:    fmt.Sprintf("支付方式: %s", payChannel),
		}).Error
	})
}

// GetOrderLogs 获取订单操作日志
func (l *OrderLogic) GetOrderLogs(orderID int64) ([]model.OrderLog, error) {
	var logs []model.OrderLog
	err := l.svc.DB.Where("order_id = ?", orderID).Order("created_at DESC").Find(&logs).Error
	return logs, err
}

// 桌台相关

func (l *OrderLogic) ListTables(shopID int64) ([]model.TableInfo, error) {
	var tables []model.TableInfo
	err := l.svc.DB.Where("shop_id = ?", shopID).Order("table_no ASC").Find(&tables).Error
	return tables, err
}

func (l *OrderLogic) GetTable(shopID int64, tableNo string) (*model.TableInfo, error) {
	var table model.TableInfo
	err := l.svc.DB.Where("shop_id = ? AND table_no = ?", shopID, tableNo).First(&table).Error
	return &table, err
}

// 排队相关

func (l *OrderLogic) CreateQueue(shopID int64, phone string, peopleCount int) (*model.QueueRecord, error) {
	queueNo := fmt.Sprintf("Q%s%03d", time.Now().Format("01021504"), time.Now().UnixNano()%1000)
	record := &model.QueueRecord{
		ShopID:      shopID,
		QueueNo:     queueNo,
		Phone:       phone,
		PeopleCount: peopleCount,
		Status:      0,
	}
	err := l.svc.DB.Create(record).Error
	return record, err
}

func (l *OrderLogic) ListQueues(shopID int64, status int8) ([]model.QueueRecord, error) {
	var records []model.QueueRecord
	query := l.svc.DB.Where("shop_id = ?", shopID)
	if status >= 0 {
		query = query.Where("status = ?", status)
	}
	err := query.Order("created_at ASC").Find(&records).Error
	return records, err
}

func (l *OrderLogic) CallQueue(id int64) error {
	now := time.Now()
	return l.svc.DB.Model(&model.QueueRecord{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":    1,
		"called_at": now,
	}).Error
}

func (l *OrderLogic) SeatQueue(id int64) error {
	now := time.Now()
	return l.svc.DB.Model(&model.QueueRecord{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":    2,
		"seated_at": now,
	}).Error
}

// 桌台管理

func (l *OrderLogic) CreateTable(shopID int64, tableNo string, capacity int, area string) (*model.TableInfo, error) {
	table := &model.TableInfo{
		ShopID:   shopID,
		TableNo:  tableNo,
		Capacity: capacity,
		Area:     area,
		Status:   model.TableStatusFree,
	}
	err := l.svc.DB.Create(table).Error
	return table, err
}

func (l *OrderLogic) UpdateTable(id int64, tableNo string, capacity *int, area string, status *int8) error {
	updates := map[string]interface{}{}
	if tableNo != "" {
		updates["table_no"] = tableNo
	}
	if capacity != nil {
		updates["capacity"] = *capacity
	}
	if area != "" {
		updates["area"] = area
	}
	if status != nil {
		updates["status"] = *status
	}
	return l.svc.DB.Model(&model.TableInfo{}).Where("id = ?", id).Updates(updates).Error
}

func (l *OrderLogic) DeleteTable(id int64) error {
	var table model.TableInfo
	if err := l.svc.DB.First(&table, id).Error; err != nil {
		return err
	}
	if table.Status == model.TableStatusDining {
		return fmt.Errorf("cannot delete table in use")
	}
	return l.svc.DB.Delete(&model.TableInfo{}, id).Error
}

// 排队取消

func (l *OrderLogic) CancelQueue(id int64) error {
	return l.svc.DB.Model(&model.QueueRecord{}).Where("id = ?", id).Update("status", 3).Error
}

// 统计相关

func (l *OrderLogic) GetOrderStatistics(shopID int64, period string) (map[string]interface{}, error) {
	now := time.Now()
	var startTime time.Time
	switch period {
	case "week":
		startTime = now.AddDate(0, 0, -7)
	case "month":
		startTime = now.AddDate(0, -1, 0)
	default: // today
		startTime = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	}

	var result struct {
		TotalAmount float64
		OrderCount  int64
		AvgAmount   float64
	}
	l.svc.DB.Model(&model.Order{}).
		Where("shop_id = ? AND created_at >= ? AND status != ?", shopID, startTime, model.OrderStatusCancelled).
		Select("COALESCE(SUM(total_amount),0) as total_amount, COUNT(*) as order_count, COALESCE(AVG(total_amount),0) as avg_amount").
		Scan(&result)

	var completedCount int64
	l.svc.DB.Model(&model.Order{}).
		Where("shop_id = ? AND created_at >= ? AND status = ?", shopID, startTime, model.OrderStatusCompleted).
		Count(&completedCount)

	var tableCount int64
	l.svc.DB.Model(&model.TableInfo{}).Where("shop_id = ?", shopID).Count(&tableCount)

	turnoverRate := float64(0)
	if tableCount > 0 {
		turnoverRate = float64(completedCount) / float64(tableCount)
	}

	return map[string]interface{}{
		"total_amount":  result.TotalAmount,
		"order_count":   result.OrderCount,
		"avg_amount":    result.AvgAmount,
		"turnover_rate": turnoverRate,
	}, nil
}

func (l *OrderLogic) GetDailyRevenue(shopID int64, days int) ([]map[string]interface{}, error) {
	var results []struct {
		Date        string
		TotalAmount float64
		OrderCount  int64
	}
	err := l.svc.DB.Model(&model.Order{}).
		Where("shop_id = ? AND status != ?", shopID, model.OrderStatusCancelled).
		Select("DATE(created_at) as date, SUM(total_amount) as total_amount, COUNT(*) as order_count").
		Group("DATE(created_at)").
		Order("date DESC").
		Limit(days).
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	list := make([]map[string]interface{}, len(results))
	for i, r := range results {
		list[i] = map[string]interface{}{
			"date":         r.Date,
			"total_amount": r.TotalAmount,
			"order_count":  r.OrderCount,
		}
	}
	return list, nil
}

func (l *OrderLogic) GetTopDishes(shopID int64, limit int) ([]map[string]interface{}, error) {
	var results []struct {
		DishID   int64
		DishName string
		Quantity int
		Revenue  float64
	}
	err := l.svc.DB.Table("order_item oi").
		Joins("JOIN `order` o ON o.id = oi.order_id").
		Where("o.shop_id = ? AND o.status = ?", shopID, model.OrderStatusCompleted).
		Select("oi.dish_id, oi.dish_name, SUM(oi.quantity) as quantity, SUM(oi.subtotal) as revenue").
		Group("oi.dish_id, oi.dish_name").
		Order("quantity DESC").
		Limit(limit).
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	list := make([]map[string]interface{}, len(results))
	for i, r := range results {
		list[i] = map[string]interface{}{
			"dish_id":   r.DishID,
			"dish_name": r.DishName,
			"quantity":  r.Quantity,
			"revenue":   r.Revenue,
		}
	}
	return list, nil
}

// ========== 支出管理 ==========

type CreateExpenseReq struct {
	Category    string  `json:"category"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
	ExpenseDate string  `json:"expense_date"`
}

type UpdateExpenseReq struct {
	Category    *string  `json:"category"`
	Amount      *float64 `json:"amount"`
	Description *string  `json:"description"`
	ExpenseDate *string  `json:"expense_date"`
}

func (l *OrderLogic) CreateExpense(shopID int64, req *CreateExpenseReq) (*model.Expense, error) {
	expense := &model.Expense{
		ShopID:      shopID,
		Category:    req.Category,
		Amount:      req.Amount,
		Description: req.Description,
		ExpenseDate: req.ExpenseDate,
	}
	err := l.svc.DB.Create(expense).Error
	return expense, err
}

func (l *OrderLogic) ListExpenses(shopID int64, startDate, endDate, category string, page, pageSize int) ([]model.Expense, int64, error) {
	var expenses []model.Expense
	var total int64

	query := l.svc.DB.Model(&model.Expense{}).Where("shop_id = ?", shopID)
	if startDate != "" {
		query = query.Where("expense_date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("expense_date <= ?", endDate)
	}
	if category != "" {
		query = query.Where("category = ?", category)
	}

	query.Count(&total)
	err := query.Order("expense_date DESC, id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&expenses).Error
	return expenses, total, err
}

func (l *OrderLogic) UpdateExpense(id int64, req *UpdateExpenseReq) error {
	updates := map[string]interface{}{}
	if req.Category != nil {
		updates["category"] = *req.Category
	}
	if req.Amount != nil {
		updates["amount"] = *req.Amount
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.ExpenseDate != nil {
		updates["expense_date"] = *req.ExpenseDate
	}
	return l.svc.DB.Model(&model.Expense{}).Where("id = ?", id).Updates(updates).Error
}

func (l *OrderLogic) DeleteExpense(id int64) error {
	return l.svc.DB.Delete(&model.Expense{}, id).Error
}

// ========== 票据管理 ==========

type CreateInvoiceReq struct {
	InvoiceNo   string  `json:"invoice_no"`
	Type        int8    `json:"type"`
	Amount      float64 `json:"amount"`
	TaxAmount   float64 `json:"tax_amount"`
	Title       string  `json:"title"`
	TaxNo       string  `json:"tax_no"`
	Content     string  `json:"content"`
	Status      int8    `json:"status"`
	InvoiceDate string  `json:"invoice_date"`
	Remark      string  `json:"remark"`
}

type UpdateInvoiceReq struct {
	InvoiceNo   *string  `json:"invoice_no"`
	Type        *int8    `json:"type"`
	Amount      *float64 `json:"amount"`
	TaxAmount   *float64 `json:"tax_amount"`
	Title       *string  `json:"title"`
	TaxNo       *string  `json:"tax_no"`
	Content     *string  `json:"content"`
	Status      *int8    `json:"status"`
	InvoiceDate *string  `json:"invoice_date"`
	Remark      *string  `json:"remark"`
}

func (l *OrderLogic) CreateInvoice(shopID int64, req *CreateInvoiceReq) (*model.Invoice, error) {
	invoice := &model.Invoice{
		ShopID:      shopID,
		InvoiceNo:   req.InvoiceNo,
		Type:        req.Type,
		Amount:      req.Amount,
		TaxAmount:   req.TaxAmount,
		Title:       req.Title,
		TaxNo:       req.TaxNo,
		Content:     req.Content,
		Status:      req.Status,
		InvoiceDate: req.InvoiceDate,
		Remark:      req.Remark,
	}
	if invoice.Status == 0 {
		invoice.Status = 1
	}
	if invoice.Type == 0 {
		invoice.Type = 1
	}
	err := l.svc.DB.Create(invoice).Error
	return invoice, err
}

func (l *OrderLogic) ListInvoices(shopID int64, startDate, endDate, invoiceType string, page, pageSize int) ([]model.Invoice, int64, error) {
	var invoices []model.Invoice
	var total int64

	query := l.svc.DB.Model(&model.Invoice{}).Where("shop_id = ?", shopID)
	if startDate != "" {
		query = query.Where("invoice_date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("invoice_date <= ?", endDate)
	}
	if invoiceType != "" {
		query = query.Where("type = ?", invoiceType)
	}

	query.Count(&total)
	err := query.Order("invoice_date DESC, id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&invoices).Error
	return invoices, total, err
}

func (l *OrderLogic) GetInvoice(id int64) (*model.Invoice, error) {
	var invoice model.Invoice
	err := l.svc.DB.Where("id = ?", id).First(&invoice).Error
	return &invoice, err
}

func (l *OrderLogic) UpdateInvoice(id int64, req *UpdateInvoiceReq) error {
	updates := map[string]interface{}{}
	if req.InvoiceNo != nil {
		updates["invoice_no"] = *req.InvoiceNo
	}
	if req.Type != nil {
		updates["type"] = *req.Type
	}
	if req.Amount != nil {
		updates["amount"] = *req.Amount
	}
	if req.TaxAmount != nil {
		updates["tax_amount"] = *req.TaxAmount
	}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.TaxNo != nil {
		updates["tax_no"] = *req.TaxNo
	}
	if req.Content != nil {
		updates["content"] = *req.Content
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.InvoiceDate != nil {
		updates["invoice_date"] = *req.InvoiceDate
	}
	if req.Remark != nil {
		updates["remark"] = *req.Remark
	}
	return l.svc.DB.Model(&model.Invoice{}).Where("id = ?", id).Updates(updates).Error
}

func (l *OrderLogic) DeleteInvoice(id int64) error {
	return l.svc.DB.Delete(&model.Invoice{}, id).Error
}

// ========== 营收分析 ==========

func (l *OrderLogic) GetRevenueOverview(shopID int64, startDate, endDate string) (map[string]interface{}, error) {
	// 收入：未取消的订单（堂食/自提不要求已支付）
	var income struct {
		Total      float64
		OrderCount int64
		AvgOrder   float64
	}
	orderQuery := l.svc.DB.Model(&model.Order{}).
		Where("shop_id = ? AND status NOT IN (?)", shopID, []int8{model.OrderStatusCancelled, model.OrderStatusPending})
	if startDate != "" {
		orderQuery = orderQuery.Where("created_at >= ?", startDate)
	}
	if endDate != "" {
		orderQuery = orderQuery.Where("created_at <= ?", endDate+" 23:59:59")
	}
	orderQuery.Select("COALESCE(SUM(pay_amount),0) as total, COUNT(*) as order_count, COALESCE(AVG(pay_amount),0) as avg_order").Scan(&income)

	// 支出
	var expenseTotal float64
	expQuery := l.svc.DB.Model(&model.Expense{}).Where("shop_id = ?", shopID)
	if startDate != "" {
		expQuery = expQuery.Where("expense_date >= ?", startDate)
	}
	if endDate != "" {
		expQuery = expQuery.Where("expense_date <= ?", endDate)
	}
	expQuery.Select("COALESCE(SUM(amount),0)").Scan(&expenseTotal)

	// 最大支出类别
	var topExpense struct {
		Category string
		Amount   float64
	}
	topQuery := l.svc.DB.Model(&model.Expense{}).Where("shop_id = ?", shopID)
	if startDate != "" {
		topQuery = topQuery.Where("expense_date >= ?", startDate)
	}
	if endDate != "" {
		topQuery = topQuery.Where("expense_date <= ?", endDate)
	}
	topQuery.Select("category, SUM(amount) as amount").Group("category").Order("amount DESC").Limit(1).Scan(&topExpense)

	return map[string]interface{}{
		"income":      income.Total,
		"expense":     expenseTotal,
		"profit":      income.Total - expenseTotal,
		"order_count": income.OrderCount,
		"avg_order":   income.AvgOrder,
		"top_expense": topExpense.Category,
	}, nil
}

func (l *OrderLogic) GetRevenueTrend(shopID int64, startDate, endDate, groupBy string) ([]map[string]interface{}, error) {
	var dateExpr string
	switch groupBy {
	case "week":
		dateExpr = "DATE(DATE_SUB(created_at, INTERVAL WEEKDAY(created_at) DAY))"
	case "month":
		dateExpr = "DATE_FORMAT(created_at, '%Y-%m-01')"
	default:
		dateExpr = "DATE(created_at)"
	}

	// 收入趋势
	type TrendRow struct {
		Date  string
		Total float64
	}
	var incomeRows []TrendRow
	incomeQ := l.svc.DB.Model(&model.Order{}).
		Where("shop_id = ? AND status NOT IN (?)", shopID, []int8{model.OrderStatusCancelled, model.OrderStatusPending})
	if startDate != "" {
		incomeQ = incomeQ.Where("created_at >= ?", startDate)
	}
	if endDate != "" {
		incomeQ = incomeQ.Where("created_at <= ?", endDate+" 23:59:59")
	}
	incomeQ.Select(dateExpr+" as date, SUM(pay_amount) as total").Group("date").Order("date").Scan(&incomeRows)

	// 支出趋势
	var expenseRows []TrendRow
	expQ := l.svc.DB.Model(&model.Expense{}).Where("shop_id = ?", shopID)
	if startDate != "" {
		expQ = expQ.Where("expense_date >= ?", startDate)
	}
	if endDate != "" {
		expQ = expQ.Where("expense_date <= ?", endDate)
	}
	expDateExpr := "expense_date"
	if groupBy == "month" {
		expDateExpr = "DATE_FORMAT(expense_date, '%Y-%m-01')"
	}
	expQ.Select(expDateExpr+" as date, SUM(amount) as total").Group("date").Order("date").Scan(&expenseRows)

	// 合并
	incomeMap := make(map[string]float64)
	for _, r := range incomeRows {
		incomeMap[r.Date] += r.Total
	}
	expenseMap := make(map[string]float64)
	for _, r := range expenseRows {
		expenseMap[r.Date] += r.Total
	}

	// 收集所有日期
	dateSet := make(map[string]bool)
	for d := range incomeMap {
		dateSet[d] = true
	}
	for d := range expenseMap {
		dateSet[d] = true
	}
	var dates []string
	for d := range dateSet {
		dates = append(dates, d)
	}
	// 简单排序
	for i := 0; i < len(dates); i++ {
		for j := i + 1; j < len(dates); j++ {
			if dates[i] > dates[j] {
				dates[i], dates[j] = dates[j], dates[i]
			}
		}
	}

	list := make([]map[string]interface{}, len(dates))
	for i, d := range dates {
		inc := incomeMap[d]
		exp := expenseMap[d]
		list[i] = map[string]interface{}{
			"date":    d,
			"income":  inc,
			"expense": exp,
			"profit":  inc - exp,
		}
	}
	return list, nil
}

func (l *OrderLogic) GetExpenseCategory(shopID int64, startDate, endDate string) ([]map[string]interface{}, error) {
	type CatRow struct {
		Category string
		Amount   float64
	}
	var rows []CatRow
	query := l.svc.DB.Model(&model.Expense{}).Where("shop_id = ?", shopID)
	if startDate != "" {
		query = query.Where("expense_date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("expense_date <= ?", endDate)
	}
	query.Select("category, SUM(amount) as amount").Group("category").Order("amount DESC").Scan(&rows)

	var total float64
	for _, r := range rows {
		total += r.Amount
	}

	list := make([]map[string]interface{}, len(rows))
	for i, r := range rows {
		ratio := float64(0)
		if total > 0 {
			ratio = r.Amount / total * 100
		}
		list[i] = map[string]interface{}{
			"category": r.Category,
			"amount":   r.Amount,
			"ratio":    ratio,
		}
	}
	return list, nil
}

// 状态机校验
func isValidTransition(from, to int8) bool {
	transitions := map[int8][]int8{
		model.OrderStatusPending:   {model.OrderStatusConfirmed, model.OrderStatusCancelled},
		model.OrderStatusConfirmed: {model.OrderStatusCooking, model.OrderStatusCancelled},
		model.OrderStatusCooking:   {model.OrderStatusReady, model.OrderStatusCancelled},
		model.OrderStatusReady:     {model.OrderStatusCompleted},
	}
	allowed, ok := transitions[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

// 生成订单号
func generateOrderNo(shopID int64) string {
	return fmt.Sprintf("ORD%d%s%04d", shopID, time.Now().Format("20060102150405"), time.Now().UnixNano()%10000)
}
