package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"mode-v2/common/constants"
	"mode-v2/common/response"
	"mode-v2/service/order/internal/logic"
	"mode-v2/service/order/internal/svc"
)

type OrderHandler struct {
	svc   *svc.ServiceContext
	logic *logic.OrderLogic
}

func NewOrderHandler(svc *svc.ServiceContext) *OrderHandler {
	return &OrderHandler{
		svc:   svc,
		logic: logic.NewOrderLogic(svc),
	}
}

func (h *OrderHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	// 订单
	case path == "/api/order/orders" && r.Method == http.MethodPost:
		h.CreateOrder(w, r)
	case path == "/api/order/orders" && r.Method == http.MethodGet:
		h.ListOrders(w, r)
	case strings.HasPrefix(path, "/api/order/orders/") && strings.HasSuffix(path, "/logs") && r.Method == http.MethodGet:
		h.GetOrderLogs(w, r)
	case strings.HasPrefix(path, "/api/order/orders/") && r.Method == http.MethodGet:
		h.GetOrder(w, r)
	case strings.HasPrefix(path, "/api/order/orders/") && strings.HasSuffix(path, "/status") && r.Method == http.MethodPut:
		h.UpdateStatus(w, r)
	case strings.HasPrefix(path, "/api/order/orders/") && strings.HasSuffix(path, "/pay") && r.Method == http.MethodPost:
		h.PayOrder(w, r)

	// 桌台
	case path == "/api/order/tables" && r.Method == http.MethodGet:
		h.ListTables(w, r)
	case path == "/api/order/tables" && r.Method == http.MethodPost:
		h.CreateTable(w, r)
	case strings.HasPrefix(path, "/api/order/tables/") && r.Method == http.MethodPut:
		h.UpdateTable(w, r)
	case strings.HasPrefix(path, "/api/order/tables/") && r.Method == http.MethodDelete:
		h.DeleteTable(w, r)

	// 排队
	case path == "/api/order/queues" && r.Method == http.MethodPost:
		h.CreateQueue(w, r)
	case path == "/api/order/queues" && r.Method == http.MethodGet:
		h.ListQueues(w, r)
	case strings.HasPrefix(path, "/api/order/queues/") && strings.HasSuffix(path, "/call") && r.Method == http.MethodPut:
		h.CallQueue(w, r)
	case strings.HasPrefix(path, "/api/order/queues/") && strings.HasSuffix(path, "/seat") && r.Method == http.MethodPut:
		h.SeatQueue(w, r)
	case strings.HasPrefix(path, "/api/order/queues/") && strings.HasSuffix(path, "/cancel") && r.Method == http.MethodPut:
		h.CancelQueue(w, r)

	// 统计
	case path == "/api/order/statistics" && r.Method == http.MethodGet:
		h.GetStatistics(w, r)
	case path == "/api/order/statistics/daily" && r.Method == http.MethodGet:
		h.GetDailyRevenue(w, r)
	case path == "/api/order/statistics/dishes" && r.Method == http.MethodGet:
		h.GetTopDishes(w, r)

	// 支出管理
	case path == "/api/order/expenses" && r.Method == http.MethodPost:
		h.CreateExpense(w, r)
	case path == "/api/order/expenses" && r.Method == http.MethodGet:
		h.ListExpenses(w, r)
	case strings.HasPrefix(path, "/api/order/expenses/") && r.Method == http.MethodPut:
		h.UpdateExpense(w, r)
	case strings.HasPrefix(path, "/api/order/expenses/") && r.Method == http.MethodDelete:
		h.DeleteExpense(w, r)

	// 票据管理
	case path == "/api/order/invoices" && r.Method == http.MethodPost:
		h.CreateInvoice(w, r)
	case path == "/api/order/invoices" && r.Method == http.MethodGet:
		h.ListInvoices(w, r)
	case strings.HasPrefix(path, "/api/order/invoices/") && r.Method == http.MethodGet:
		h.GetInvoice(w, r)
	case strings.HasPrefix(path, "/api/order/invoices/") && r.Method == http.MethodPut:
		h.UpdateInvoice(w, r)
	case strings.HasPrefix(path, "/api/order/invoices/") && r.Method == http.MethodDelete:
		h.DeleteInvoice(w, r)

	// 外卖平台回调
	case path == "/api/order/platform/callback" && r.Method == http.MethodPost:
		h.PlatformCallback(w, r)

	// 营收分析
	case path == "/api/order/analytics/overview" && r.Method == http.MethodGet:
		h.GetRevenueOverview(w, r)
	case path == "/api/order/analytics/trend" && r.Method == http.MethodGet:
		h.GetRevenueTrend(w, r)
	case path == "/api/order/analytics/category" && r.Method == http.MethodGet:
		h.GetExpenseCategory(w, r)

	default:
		response.Fail(w, 404, "not found")
	}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	memberID := getMemberID(r)
	var req logic.CreateOrderReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if len(req.Items) == 0 {
		response.Fail(w, 400, "items required")
		return
	}
	req.Operator = getOperator(r)

	order, err := h.logic.CreateOrder(shopID, memberID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, order)
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/order/orders/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	order, err := h.logic.GetOrder(id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, order)
}

func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	memberID := getMemberID(r)
	status, _ := strconv.Atoi(r.URL.Query().Get("status"))
	orderType, _ := strconv.Atoi(r.URL.Query().Get("order_type"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	orders, total, err := h.logic.ListOrders(shopID, memberID, int8(status), int8(orderType), page, pageSize)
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

func (h *OrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	// 从路径提取ID: /api/order/orders/{id}/status
	path := r.URL.Path
	path = strings.TrimPrefix(path, "/api/order/orders/")
	path = strings.TrimSuffix(path, "/status")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}

	var req struct {
		Status int8 `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}

	operator := getOperator(r)
	if err := h.logic.UpdateOrderStatus(id, req.Status, operator); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "status updated")
}

func (h *OrderHandler) PayOrder(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	path = strings.TrimPrefix(path, "/api/order/orders/")
	path = strings.TrimSuffix(path, "/pay")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}

	var req struct {
		PayChannel string `json:"pay_channel"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}

	operator := getOperator(r)
	if err := h.logic.PayOrder(id, req.PayChannel, operator); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "paid")
}

func (h *OrderHandler) GetOrderLogs(w http.ResponseWriter, r *http.Request) {
	// 从路径提取ID: /api/order/orders/{id}/logs
	path := r.URL.Path
	path = strings.TrimPrefix(path, "/api/order/orders/")
	path = strings.TrimSuffix(path, "/logs")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}

	logs, err := h.logic.GetOrderLogs(id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, logs)
}

func (h *OrderHandler) ListTables(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	tables, err := h.logic.ListTables(shopID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, tables)
}

func (h *OrderHandler) CreateQueue(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req struct {
		Phone       string `json:"phone"`
		PeopleCount int    `json:"people_count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.PeopleCount <= 0 {
		req.PeopleCount = 1
	}

	record, err := h.logic.CreateQueue(shopID, req.Phone, req.PeopleCount)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, record)
}

func (h *OrderHandler) ListQueues(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	status, _ := strconv.Atoi(r.URL.Query().Get("status"))
	records, err := h.logic.ListQueues(shopID, int8(status))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, records)
}

func (h *OrderHandler) CallQueue(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	path = strings.TrimPrefix(path, "/api/order/queues/")
	path = strings.TrimSuffix(path, "/call")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.CallQueue(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "called")
}

func (h *OrderHandler) SeatQueue(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	path = strings.TrimPrefix(path, "/api/order/queues/")
	path = strings.TrimSuffix(path, "/seat")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.SeatQueue(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "seated")
}

func (h *OrderHandler) CancelQueue(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	path = strings.TrimPrefix(path, "/api/order/queues/")
	path = strings.TrimSuffix(path, "/cancel")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.CancelQueue(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "cancelled")
}

func (h *OrderHandler) CreateTable(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req struct {
		TableNo  string `json:"table_no"`
		Capacity int    `json:"capacity"`
		Area     string `json:"area"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.TableNo == "" {
		response.Fail(w, 400, "table_no required")
		return
	}
	if req.Capacity <= 0 {
		req.Capacity = 4
	}
	if req.Area == "" {
		req.Area = "大厅"
	}
	table, err := h.logic.CreateTable(shopID, req.TableNo, req.Capacity, req.Area)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, table)
}

func (h *OrderHandler) UpdateTable(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/order/tables/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req struct {
		TableNo  string `json:"table_no"`
		Capacity *int   `json:"capacity"`
		Area     string `json:"area"`
		Status   *int8  `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.UpdateTable(id, req.TableNo, req.Capacity, req.Area, req.Status); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

func (h *OrderHandler) DeleteTable(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/order/tables/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.DeleteTable(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

func (h *OrderHandler) GetStatistics(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "today"
	}
	data, err := h.logic.GetOrderStatistics(shopID, period)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func (h *OrderHandler) GetDailyRevenue(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days <= 0 {
		days = 30
	}
	data, err := h.logic.GetDailyRevenue(shopID, days)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func (h *OrderHandler) GetTopDishes(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 10
	}
	data, err := h.logic.GetTopDishes(shopID, limit)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

// ========== 支出管理 ==========

func (h *OrderHandler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req logic.CreateExpenseReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Category == "" || req.Amount <= 0 {
		response.Fail(w, 400, "类别和金额不能为空")
		return
	}
	if req.ExpenseDate == "" {
		req.ExpenseDate = time.Now().Format("2006-01-02")
	}
	expense, err := h.logic.CreateExpense(shopID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, expense)
}

func (h *OrderHandler) ListExpenses(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	category := r.URL.Query().Get("category")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	expenses, total, err := h.logic.ListExpenses(shopID, startDate, endDate, category, page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"list":  expenses,
		"total": total,
		"page":  page,
	})
}

func (h *OrderHandler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/order/expenses/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req logic.UpdateExpenseReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.UpdateExpense(id, &req); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

func (h *OrderHandler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/order/expenses/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.DeleteExpense(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

// ========== 票据管理 ==========

func (h *OrderHandler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req logic.CreateInvoiceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Title == "" || req.Amount <= 0 {
		response.Fail(w, 400, "发票抬头和金额不能为空")
		return
	}
	if req.InvoiceDate == "" {
		req.InvoiceDate = time.Now().Format("2006-01-02")
	}
	invoice, err := h.logic.CreateInvoice(shopID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, invoice)
}

func (h *OrderHandler) ListInvoices(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	invoiceType := r.URL.Query().Get("type")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	invoices, total, err := h.logic.ListInvoices(shopID, startDate, endDate, invoiceType, page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"list":  invoices,
		"total": total,
		"page":  page,
	})
}

func (h *OrderHandler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/order/invoices/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	invoice, err := h.logic.GetInvoice(id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, invoice)
}

func (h *OrderHandler) UpdateInvoice(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/order/invoices/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req logic.UpdateInvoiceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.UpdateInvoice(id, &req); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

func (h *OrderHandler) DeleteInvoice(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/order/invoices/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.DeleteInvoice(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

// ========== 营收分析 ==========

func (h *OrderHandler) GetRevenueOverview(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	data, err := h.logic.GetRevenueOverview(shopID, startDate, endDate)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func (h *OrderHandler) GetRevenueTrend(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	groupBy := r.URL.Query().Get("group_by")
	data, err := h.logic.GetRevenueTrend(shopID, startDate, endDate, groupBy)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func (h *OrderHandler) GetExpenseCategory(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	data, err := h.logic.GetExpenseCategory(shopID, startDate, endDate)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func (h *OrderHandler) PlatformCallback(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	platformStr := r.URL.Query().Get("platform")
	if platformStr == "" {
		platformStr = r.URL.Query().Get("platform_id")
	}
	platformID, err := strconv.Atoi(platformStr)
	if err != nil || !constants.IsValidPlatform(int8(platformID)) {
		response.Fail(w, 400, "invalid or missing platform parameter")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		response.Fail(w, 400, "failed to read request body")
		return
	}

	order, err := h.logic.HandlePlatformCallback(shopID, int8(platformID), body)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, order)
}

func getShopID(r *http.Request) int64 {
	shopID, _ := strconv.ParseInt(r.Header.Get("X-Shop-ID"), 10, 64)
	if shopID == 0 {
		shopID = 1
	}
	return shopID
}

func getMemberID(r *http.Request) int64 {
	memberID, _ := strconv.ParseInt(r.Header.Get("X-Member-ID"), 10, 64)
	return memberID
}

func getOperator(r *http.Request) string {
	operator := r.Header.Get("X-User-ID")
	if operator == "" {
		operator = "system"
	}
	return operator
}

func extractID(path, prefix string) (int64, error) {
	idStr := strings.TrimPrefix(path, prefix)
	idStr = strings.Split(idStr, "/")[0]
	return strconv.ParseInt(idStr, 10, 64)
}
