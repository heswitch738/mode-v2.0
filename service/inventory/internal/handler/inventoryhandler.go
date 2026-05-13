package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"mode-v2/common/response"
	"mode-v2/service/inventory/internal/logic"
	"mode-v2/service/inventory/internal/svc"
)

type InventoryHandler struct {
	svc   *svc.ServiceContext
	logic *logic.InventoryLogic
}

func NewInventoryHandler(svc *svc.ServiceContext) *InventoryHandler {
	return &InventoryHandler{
		svc:   svc,
		logic: logic.NewInventoryLogic(svc),
	}
}

func (h *InventoryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	// 原料
	case path == "/api/inventory/ingredients" && r.Method == http.MethodGet:
		h.ListIngredients(w, r)
	case path == "/api/inventory/ingredients" && r.Method == http.MethodPost:
		h.CreateIngredient(w, r)
	case strings.HasPrefix(path, "/api/inventory/ingredients/") && r.Method == http.MethodPut:
		h.UpdateIngredient(w, r)
	case strings.HasPrefix(path, "/api/inventory/ingredients/") && r.Method == http.MethodDelete:
		h.DeleteIngredient(w, r)

	// 库存
	case path == "/api/inventory/stocks" && r.Method == http.MethodGet:
		h.ListStocks(w, r)
	case strings.HasPrefix(path, "/api/inventory/stocks/") && strings.HasSuffix(path, "/warning-line") && r.Method == http.MethodPut:
		h.UpdateStockWarningLine(w, r)
	case strings.HasPrefix(path, "/api/inventory/stocks/") && r.Method == http.MethodDelete:
		h.DeleteStock(w, r)
	case path == "/api/inventory/stocks/in" && r.Method == http.MethodPost:
		h.StockIn(w, r)
	case path == "/api/inventory/stocks/out" && r.Method == http.MethodPost:
		h.StockOut(w, r)
	case path == "/api/inventory/stocks/adjust" && r.Method == http.MethodPost:
		h.AdjustStock(w, r)
	case path == "/api/inventory/stocks/warning" && r.Method == http.MethodGet:
		h.GetWarningStocks(w, r)

	// 库存流水
	case path == "/api/inventory/stock-logs" && r.Method == http.MethodGet:
		h.GetStockLogs(w, r)

	// BOM
	case path == "/api/inventory/bom" && r.Method == http.MethodGet:
		h.GetDishBOM(w, r)
	case path == "/api/inventory/bom" && r.Method == http.MethodPost:
		h.SetDishBOM(w, r)

	// 采购建议
	case path == "/api/inventory/purchase-suggestions" && r.Method == http.MethodGet:
		h.GetPurchaseSuggestions(w, r)

	// 订单扣减
	case path == "/api/inventory/deduct" && r.Method == http.MethodPost:
		h.DeductByOrder(w, r)

	// 采购单
	case path == "/api/inventory/purchase-orders" && r.Method == http.MethodPost:
		h.CreatePurchaseOrder(w, r)
	case path == "/api/inventory/purchase-orders" && r.Method == http.MethodGet:
		h.ListPurchaseOrders(w, r)
	case strings.HasPrefix(path, "/api/inventory/purchase-orders/") && strings.HasSuffix(path, "/audit") && r.Method == http.MethodPut:
		h.AuditPurchaseOrder(w, r)
	case strings.HasPrefix(path, "/api/inventory/purchase-orders/") && strings.HasSuffix(path, "/receive") && r.Method == http.MethodPut:
		h.ReceivePurchaseOrder(w, r)
	case strings.HasPrefix(path, "/api/inventory/purchase-orders/") && r.Method == http.MethodGet:
		h.GetPurchaseOrder(w, r)

	default:
		response.Fail(w, 404, "not found")
	}
}

func (h *InventoryHandler) ListIngredients(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	category := r.URL.Query().Get("category")
	ingredients, err := h.logic.ListIngredients(shopID, category)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, ingredients)
}

func (h *InventoryHandler) CreateIngredient(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req struct {
		Name        string  `json:"name"`
		Unit        string  `json:"unit"`
		Category    string  `json:"category"`
		WarningLine float64 `json:"warning_line"`
		CostPrice   float64 `json:"cost_price"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Name == "" || req.Unit == "" {
		response.Fail(w, 400, "name and unit required")
		return
	}
	ingredient, err := h.logic.CreateIngredient(shopID, req.Name, req.Unit, req.Category, req.WarningLine, req.CostPrice)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, ingredient)
}

func (h *InventoryHandler) UpdateIngredient(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/inventory/ingredients/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req struct {
		Name     string `json:"name"`
		Unit     string `json:"unit"`
		Category string `json:"category"`
		Status   *int8  `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.UpdateIngredient(id, req.Name, req.Unit, req.Category, req.Status); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

func (h *InventoryHandler) DeleteIngredient(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/inventory/ingredients/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.DeleteIngredient(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

func (h *InventoryHandler) ListStocks(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	warningOnly := r.URL.Query().Get("warning") == "true"
	stocks, err := h.logic.ListStocks(shopID, warningOnly)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, stocks)
}

func (h *InventoryHandler) DeleteStock(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/inventory/stocks/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.DeleteStock(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

func (h *InventoryHandler) UpdateStockWarningLine(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/inventory/stocks/")
	path = strings.TrimSuffix(path, "/warning-line")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req struct {
		WarningLine float64 `json:"warning_line"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.UpdateStockWarningLine(id, req.WarningLine); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

func (h *InventoryHandler) StockIn(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req struct {
		IngredientID int64   `json:"ingredient_id"`
		Quantity     float64 `json:"quantity"`
		CostPrice    float64 `json:"cost_price"`
		Reason       string  `json:"reason"`
		Operator     string  `json:"operator"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Quantity <= 0 {
		response.Fail(w, 400, "quantity must be positive")
		return
	}
	if req.CostPrice <= 0 {
		response.Fail(w, 400, "cost_price must be positive")
		return
	}
	if err := h.logic.StockIn(shopID, req.IngredientID, req.Quantity, req.CostPrice, req.Reason, req.Operator); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "stock in success")
}

func (h *InventoryHandler) StockOut(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req struct {
		IngredientID int64   `json:"ingredient_id"`
		Quantity     float64 `json:"quantity"`
		Reason       string  `json:"reason"`
		Operator     string  `json:"operator"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Quantity <= 0 {
		response.Fail(w, 400, "quantity must be positive")
		return
	}
	if err := h.logic.StockOut(shopID, req.IngredientID, req.Quantity, req.Reason, nil, req.Operator); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "stock out success")
}

func (h *InventoryHandler) AdjustStock(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req struct {
		IngredientID int64   `json:"ingredient_id"`
		NewQuantity  float64 `json:"new_quantity"`
		Reason       string  `json:"reason"`
		Operator     string  `json:"operator"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.AdjustStock(shopID, req.IngredientID, req.NewQuantity, req.Reason, req.Operator); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "adjusted")
}

func (h *InventoryHandler) GetWarningStocks(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	stocks, err := h.logic.GetWarningStocks(shopID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, stocks)
}

func (h *InventoryHandler) GetStockLogs(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	ingredientID, _ := strconv.ParseInt(r.URL.Query().Get("ingredient_id"), 10, 64)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	logs, total, err := h.logic.GetStockLogs(shopID, ingredientID, page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"list":  logs,
		"total": total,
		"page":  page,
	})
}

func (h *InventoryHandler) GetDishBOM(w http.ResponseWriter, r *http.Request) {
	dishID, _ := strconv.ParseInt(r.URL.Query().Get("dish_id"), 10, 64)
	if dishID == 0 {
		response.Fail(w, 400, "dish_id required")
		return
	}
	items, err := h.logic.GetDishBOM(dishID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, items)
}

func (h *InventoryHandler) SetDishBOM(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DishID int64              `json:"dish_id"`
		Items  []logic.BOMItem    `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.DishID == 0 {
		response.Fail(w, 400, "dish_id required")
		return
	}
	if err := h.logic.SetDishBOM(req.DishID, req.Items); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "BOM set")
}

func (h *InventoryHandler) GetPurchaseSuggestions(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	suggestions, err := h.logic.GetPurchaseSuggestions(shopID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, suggestions)
}

func (h *InventoryHandler) DeductByOrder(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req struct {
		OrderID int64           `json:"order_id"`
		Items   []logic.OrderItem `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.DeductByOrder(shopID, req.OrderID, req.Items); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deducted")
}

func (h *InventoryHandler) CreatePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req logic.CreatePurchaseOrderReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if len(req.Items) == 0 {
		response.Fail(w, 400, "items required")
		return
	}
	if req.Operator == "" {
		req.Operator = r.Header.Get("X-User-ID")
	}
	po, err := h.logic.CreatePurchaseOrder(shopID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, po)
}

func (h *InventoryHandler) ListPurchaseOrders(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	status, _ := strconv.Atoi(r.URL.Query().Get("status"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	orders, total, err := h.logic.ListPurchaseOrders(shopID, int8(status), page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"list":  orders,
		"total": total,
		"page":  page,
	})
}

func (h *InventoryHandler) GetPurchaseOrder(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/inventory/purchase-orders/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	po, err := h.logic.GetPurchaseOrder(id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, po)
}

func (h *InventoryHandler) AuditPurchaseOrder(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/inventory/purchase-orders/")
	path = strings.TrimSuffix(path, "/audit")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req struct {
		Approved bool `json:"approved"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.Approved = true
	}
	if err := h.logic.AuditPurchaseOrder(id, req.Approved); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "audited")
}

func (h *InventoryHandler) ReceivePurchaseOrder(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/inventory/purchase-orders/")
	path = strings.TrimSuffix(path, "/receive")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var body struct {
		ReceiveDate string `json:"receive_date"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	operator := r.Header.Get("X-User-ID")
	if err := h.logic.ReceivePurchaseOrder(id, operator, body.ReceiveDate); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "received")
}

func getShopID(r *http.Request) int64 {
	shopID, _ := strconv.ParseInt(r.Header.Get("X-Shop-ID"), 10, 64)
	if shopID == 0 {
		shopID = 1
	}
	return shopID
}

func extractID(path, prefix string) (int64, error) {
	idStr := strings.TrimPrefix(path, prefix)
	idStr = strings.Split(idStr, "/")[0]
	return strconv.ParseInt(idStr, 10, 64)
}
