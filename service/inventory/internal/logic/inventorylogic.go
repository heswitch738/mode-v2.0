package logic

import (
	"fmt"
	"time"

	"mode-v2/service/inventory/internal/model"
	"mode-v2/service/inventory/internal/svc"

	"gorm.io/gorm"
)

type InventoryLogic struct {
	svc *svc.ServiceContext
}

func NewInventoryLogic(svc *svc.ServiceContext) *InventoryLogic {
	return &InventoryLogic{svc: svc}
}

// 原料相关

func (l *InventoryLogic) ListIngredients(shopID int64, category string) ([]model.Ingredient, error) {
	var ingredients []model.Ingredient
	query := l.svc.DB.Where("shop_id = ? AND status = 1", shopID)
	if category != "" {
		query = query.Where("category = ?", category)
	}
	err := query.Order("category ASC, name ASC").Find(&ingredients).Error
	return ingredients, err
}

func (l *InventoryLogic) CreateIngredient(shopID int64, name, unit, category string, warningLine, costPrice float64) (*model.Ingredient, error) {
	ingredient := &model.Ingredient{
		ShopID:   shopID,
		Name:     name,
		Unit:     unit,
		Category: category,
		Status:   1,
	}
	err := l.svc.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(ingredient).Error; err != nil {
			return err
		}
		stock := &model.Stock{
			ShopID:       shopID,
			IngredientID: ingredient.ID,
			Quantity:     0,
			WarningLine:  warningLine,
			CostPrice:    costPrice,
		}
		return tx.Create(stock).Error
	})
	return ingredient, err
}

func (l *InventoryLogic) DeleteIngredient(id int64) error {
	return l.svc.DB.Model(&model.Ingredient{}).Where("id = ?", id).Update("status", 0).Error
}

func (l *InventoryLogic) UpdateIngredient(id int64, name, unit, category string, status *int8) error {
	updates := map[string]interface{}{}
	if name != "" {
		updates["name"] = name
	}
	if unit != "" {
		updates["unit"] = unit
	}
	if category != "" {
		updates["category"] = category
	}
	if status != nil {
		updates["status"] = *status
	}
	return l.svc.DB.Model(&model.Ingredient{}).Where("id = ?", id).Updates(updates).Error
}

// 库存相关

func (l *InventoryLogic) ListStocks(shopID int64, warningOnly bool) ([]model.Stock, error) {
	var stocks []model.Stock
	query := l.svc.DB.Preload("Ingredient").Where("shop_id = ?", shopID)
	if warningOnly {
		query = query.Where("quantity <= warning_line AND warning_line > 0")
	}
	err := query.Find(&stocks).Error
	return stocks, err
}

func (l *InventoryLogic) DeleteStock(id int64) error {
	return l.svc.DB.Delete(&model.Stock{}, id).Error
}

func (l *InventoryLogic) UpdateStockWarningLine(id int64, warningLine float64) error {
	return l.svc.DB.Model(&model.Stock{}).Where("id = ?", id).Update("warning_line", warningLine).Error
}

func (l *InventoryLogic) GetStock(shopID, ingredientID int64) (*model.Stock, error) {
	var stock model.Stock
	err := l.svc.DB.Preload("Ingredient").
		Where("shop_id = ? AND ingredient_id = ?", shopID, ingredientID).
		First(&stock).Error
	return &stock, err
}

// StockIn 入库
func (l *InventoryLogic) StockIn(shopID, ingredientID int64, quantity, costPrice float64, reason, operator string) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		var stock model.Stock
		err := tx.Where("shop_id = ? AND ingredient_id = ?", shopID, ingredientID).First(&stock).Error
		if err == gorm.ErrRecordNotFound {
			// 创建新库存记录
			stock = model.Stock{
				ShopID:       shopID,
				IngredientID: ingredientID,
				Quantity:     quantity,
				CostPrice:    costPrice,
			}
			if err := tx.Create(&stock).Error; err != nil {
				return err
			}
			l.createStockLog(tx, shopID, ingredientID, quantity, 0, quantity, costPrice, model.StockTypeIn, reason, nil, operator)
		} else if err != nil {
			return err
		} else {
			beforeQty := stock.Quantity
			stock.Quantity += quantity
			stock.CostPrice = costPrice
			if err := tx.Save(&stock).Error; err != nil {
				return err
			}
			// 记录流水
			l.createStockLog(tx, shopID, ingredientID, quantity, beforeQty, stock.Quantity, costPrice, model.StockTypeIn, reason, nil, operator)
		}

		// 自动创建支出记录
		now := time.Now()
		expense := &model.Expense{
			ShopID:      shopID,
			Category:    "食材采购",
			Amount:      costPrice * quantity,
			Description: reason,
			ExpenseDate: now.Format("2006-01-02"),
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		return tx.Create(expense).Error
	})
}

// StockOut 出库（订单扣减）
func (l *InventoryLogic) StockOut(shopID, ingredientID int64, quantity float64, reason string, refID *int64, operator string) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		var stock model.Stock
		err := tx.Where("shop_id = ? AND ingredient_id = ?", shopID, ingredientID).First(&stock).Error
		if err != nil {
			return fmt.Errorf("stock not found for ingredient %d", ingredientID)
		}

		beforeQty := stock.Quantity
		if beforeQty < quantity {
			return fmt.Errorf("insufficient stock: have %.2f, need %.2f", beforeQty, quantity)
		}

		stock.Quantity -= quantity
		if err := tx.Save(&stock).Error; err != nil {
			return err
		}

		l.createStockLog(tx, shopID, ingredientID, -quantity, beforeQty, stock.Quantity, stock.CostPrice, model.StockTypeOrder, reason, refID, operator)
		return nil
	})
}

// DeductByOrder 根据订单扣减库存（自动计算BOM）
func (l *InventoryLogic) DeductByOrder(shopID int64, orderID int64, items []OrderItem) error {
	for _, item := range items {
		// 查询菜品的原料BOM
		var dishIngredients []model.DishIngredient
		if err := l.svc.DB.Where("dish_id = ?", item.DishID).Find(&dishIngredients).Error; err != nil {
			return err
		}

		for _, di := range dishIngredients {
			totalQty := di.Quantity * float64(item.Quantity)
			reason := fmt.Sprintf("订单扣减: 菜品%d x%d", item.DishID, item.Quantity)
			if err := l.StockOut(shopID, di.IngredientID, totalQty, reason, &orderID, "system"); err != nil {
				return err
			}
		}
	}
	return nil
}

type OrderItem struct {
	DishID   int64
	Quantity int
}

// AdjustStock 盘点调整
func (l *InventoryLogic) AdjustStock(shopID, ingredientID int64, newQty float64, reason, operator string) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		var stock model.Stock
		err := tx.Where("shop_id = ? AND ingredient_id = ?", shopID, ingredientID).First(&stock).Error
		if err != nil {
			return err
		}

		beforeQty := stock.Quantity
		changeQty := newQty - beforeQty
		stock.Quantity = newQty
		if err := tx.Save(&stock).Error; err != nil {
			return err
		}

		l.createStockLog(tx, shopID, ingredientID, changeQty, beforeQty, newQty, stock.CostPrice, model.StockTypeAdjust, reason, nil, operator)
		return nil
	})
}

// GetStockLogs 库存流水
func (l *InventoryLogic) GetStockLogs(shopID, ingredientID int64, page, pageSize int) ([]model.StockLog, int64, error) {
	var logs []model.StockLog
	var total int64

	query := l.svc.DB.Model(&model.StockLog{}).Where("shop_id = ?", shopID)
	if ingredientID > 0 {
		query = query.Where("ingredient_id = ?", ingredientID)
	}

	query.Count(&total)
	err := query.
		Preload("Ingredient").
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&logs).Error

	return logs, total, err
}

// GetWarningStocks 获取低库存预警
func (l *InventoryLogic) GetWarningStocks(shopID int64) ([]model.Stock, error) {
	var stocks []model.Stock
	err := l.svc.DB.Preload("Ingredient").
		Where("shop_id = ? AND quantity <= warning_line AND warning_line > 0", shopID).
		Find(&stocks).Error
	return stocks, err
}

// BOM管理

func (l *InventoryLogic) SetDishBOM(dishID int64, items []BOMItem) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		// 删除旧BOM
		if err := tx.Where("dish_id = ?", dishID).Delete(&model.DishIngredient{}).Error; err != nil {
			return err
		}
		// 创建新BOM
		for _, item := range items {
			di := &model.DishIngredient{
				DishID:       dishID,
				IngredientID: item.IngredientID,
				Quantity:     item.Quantity,
			}
			if err := tx.Create(di).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

type BOMItem struct {
	IngredientID int64   `json:"ingredient_id"`
	Quantity     float64 `json:"quantity"`
}

func (l *InventoryLogic) GetDishBOM(dishID int64) ([]model.DishIngredient, error) {
	var items []model.DishIngredient
	err := l.svc.DB.Preload("Ingredient").Where("dish_id = ?", dishID).Find(&items).Error
	return items, err
}

// 采购建议
func (l *InventoryLogic) GetPurchaseSuggestions(shopID int64) ([]PurchaseSuggestion, error) {
	var stocks []model.Stock
	err := l.svc.DB.Preload("Ingredient").
		Where("shop_id = ? AND quantity <= warning_line * 1.5 AND warning_line > 0", shopID).
		Find(&stocks).Error
	if err != nil {
		return nil, err
	}

	var suggestions []PurchaseSuggestion
	for _, s := range stocks {
		suggestQty := s.WarningLine*2 - s.Quantity
		if suggestQty > 0 {
			suggestions = append(suggestions, PurchaseSuggestion{
				IngredientID:   s.IngredientID,
				IngredientName: s.Ingredient.Name,
				CurrentQty:     s.Quantity,
				WarningLine:    s.WarningLine,
				SuggestQty:     suggestQty,
				Unit:           s.Ingredient.Unit,
				EstCost:        suggestQty * s.CostPrice,
			})
		}
	}
	return suggestions, nil
}

type PurchaseSuggestion struct {
	IngredientID   int64   `json:"ingredient_id"`
	IngredientName string  `json:"ingredient_name"`
	CurrentQty     float64 `json:"current_qty"`
	WarningLine    float64 `json:"warning_line"`
	SuggestQty     float64 `json:"suggest_qty"`
	Unit           string  `json:"unit"`
	EstCost        float64 `json:"est_cost"`
}

// 采购单相关

type CreatePurchaseOrderReq struct {
	Supplier string                `json:"supplier"`
	Remark   string                `json:"remark"`
	Operator string                `json:"operator"`
	Items    []PurchaseOrderItemReq `json:"items"`
}

type PurchaseOrderItemReq struct {
	IngredientID int64   `json:"ingredient_id"`
	Quantity     float64 `json:"quantity"`
	UnitPrice    float64 `json:"unit_price"`
}

func (l *InventoryLogic) CreatePurchaseOrder(shopID int64, req *CreatePurchaseOrderReq) (*model.PurchaseOrder, error) {
	orderNo := fmt.Sprintf("PO%d%s%04d", shopID, time.Now().Format("20060102150405"), time.Now().UnixNano()%10000)

	var totalAmount float64
	var items []model.PurchaseOrderItem
	for _, item := range req.Items {
		subtotal := item.UnitPrice * item.Quantity
		totalAmount += subtotal
		items = append(items, model.PurchaseOrderItem{
			IngredientID: item.IngredientID,
			Quantity:     item.Quantity,
			UnitPrice:    item.UnitPrice,
			Subtotal:     subtotal,
		})
	}

	po := &model.PurchaseOrder{
		ShopID:      shopID,
		OrderNo:     orderNo,
		Supplier:    req.Supplier,
		Status:      0,
		TotalAmount: totalAmount,
		Remark:      req.Remark,
		Operator:    req.Operator,
	}

	err := l.svc.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(po).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].PurchaseOrderID = po.ID
		}
		return tx.Create(&items).Error
	})

	po.Items = items
	return po, err
}

func (l *InventoryLogic) ListPurchaseOrders(shopID int64, status int8, page, pageSize int) ([]model.PurchaseOrder, int64, error) {
	var orders []model.PurchaseOrder
	var total int64

	query := l.svc.DB.Model(&model.PurchaseOrder{}).Where("shop_id = ?", shopID)
	if status >= 0 {
		query = query.Where("status = ?", status)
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

func (l *InventoryLogic) GetPurchaseOrder(id int64) (*model.PurchaseOrder, error) {
	var po model.PurchaseOrder
	err := l.svc.DB.Preload("Items.Ingredient").First(&po, id).Error
	return &po, err
}

func (l *InventoryLogic) AuditPurchaseOrder(id int64, approved bool) error {
	var po model.PurchaseOrder
	if err := l.svc.DB.First(&po, id).Error; err != nil {
		return err
	}
	if po.Status != 0 {
		return fmt.Errorf("only pending orders can be audited")
	}
	newStatus := int8(1) // approved
	if !approved {
		newStatus = 3 // cancelled
	}
	return l.svc.DB.Model(&po).Update("status", newStatus).Error
}

func (l *InventoryLogic) ReceivePurchaseOrder(id int64, operator string, receiveDate string) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		var po model.PurchaseOrder
		if err := tx.Preload("Items").First(&po, id).Error; err != nil {
			return err
		}
		if po.Status != 1 {
			return fmt.Errorf("only audited orders can be received")
		}

		// 逐项入库
		for _, item := range po.Items {
			var stock model.Stock
			err := tx.Where("shop_id = ? AND ingredient_id = ?", po.ShopID, item.IngredientID).First(&stock).Error
			if err == gorm.ErrRecordNotFound {
				stock = model.Stock{
					ShopID:       po.ShopID,
					IngredientID: item.IngredientID,
					Quantity:     item.Quantity,
					CostPrice:    item.UnitPrice,
				}
				if err := tx.Create(&stock).Error; err != nil {
					return err
				}
				log := &model.StockLog{
					ShopID:       po.ShopID,
					IngredientID: item.IngredientID,
					ChangeQty:    item.Quantity,
					BeforeQty:    0,
					AfterQty:     item.Quantity,
					CostPrice:    item.UnitPrice,
					Type:         model.StockTypeIn,
					Reason:       fmt.Sprintf("采购单入库: %s", po.OrderNo),
					RefID:        &po.ID,
					Operator:     operator,
					CreatedAt:    time.Now(),
				}
				tx.Create(log)
			} else if err != nil {
				return err
			} else {
				beforeQty := stock.Quantity
				stock.Quantity += item.Quantity
				stock.CostPrice = item.UnitPrice
				if err := tx.Save(&stock).Error; err != nil {
					return err
				}
				log := &model.StockLog{
					ShopID:       po.ShopID,
					IngredientID: item.IngredientID,
					ChangeQty:    item.Quantity,
					BeforeQty:    beforeQty,
					AfterQty:     stock.Quantity,
					CostPrice:    item.UnitPrice,
					Type:         model.StockTypeIn,
					Reason:       fmt.Sprintf("采购单入库: %s", po.OrderNo),
					RefID:        &po.ID,
					Operator:     operator,
					CreatedAt:    time.Now(),
				}
				tx.Create(log)
			}
		}

		// 更新采购单状态为已入库
		if err := tx.Model(&po).Update("status", 2).Error; err != nil {
			return err
		}

		// 自动创建支出记录
		now := time.Now()
		expenseDate := receiveDate
		if expenseDate == "" {
			expenseDate = now.Format("2006-01-02")
		}
		expense := &model.Expense{
			ShopID:      po.ShopID,
			Category:    "食材采购",
			Amount:      po.TotalAmount,
			Description: fmt.Sprintf("采购单入库: %s", po.OrderNo),
			ExpenseDate: expenseDate,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		return tx.Create(expense).Error
	})
}

func (l *InventoryLogic) createStockLog(tx *gorm.DB, shopID, ingredientID int64, changeQty, beforeQty, afterQty, costPrice float64, logType int8, reason string, refID *int64, operator string) {
	log := &model.StockLog{
		ShopID:       shopID,
		IngredientID: ingredientID,
		ChangeQty:    changeQty,
		BeforeQty:    beforeQty,
		AfterQty:     afterQty,
		CostPrice:    costPrice,
		Type:         logType,
		Reason:       reason,
		RefID:        refID,
		Operator:     operator,
		CreatedAt:    time.Now(),
	}
	tx.Create(log)
}
