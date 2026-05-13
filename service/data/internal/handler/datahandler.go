package handler

import (
	"net/http"
	"strconv"

	"mode-v2/common/response"
	"mode-v2/service/data/internal/logic"
	"mode-v2/service/data/internal/svc"
)

type DataHandler struct {
	svc   *svc.ServiceContext
	logic *logic.DataLogic
}

func NewDataHandler(svc *svc.ServiceContext) *DataHandler {
	return &DataHandler{
		svc:   svc,
		logic: logic.NewDataLogic(svc),
	}
}

func (h *DataHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	case path == "/api/data/overview" && r.Method == http.MethodGet:
		h.GetOverview(w, r)
	case path == "/api/data/revenue" && r.Method == http.MethodGet:
		h.GetRevenueTrend(w, r)
	case path == "/api/data/dishes" && r.Method == http.MethodGet:
		h.GetDishRanking(w, r)
	case path == "/api/data/categories" && r.Method == http.MethodGet:
		h.GetCategoryBreakdown(w, r)
	case path == "/api/data/order-types" && r.Method == http.MethodGet:
		h.GetOrderTypeBreakdown(w, r)
	default:
		response.Fail(w, 404, "not found")
	}
}

func (h *DataHandler) GetOverview(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "today"
	}

	data, err := h.logic.GetOverview(shopID, period)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func (h *DataHandler) GetRevenueTrend(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "today"
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days <= 0 {
		days = 7
	}

	data, err := h.logic.GetRevenueTrend(shopID, period, days)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func (h *DataHandler) GetDishRanking(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "today"
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 10
	}

	data, err := h.logic.GetDishRanking(shopID, period, limit)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func (h *DataHandler) GetCategoryBreakdown(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "today"
	}

	data, err := h.logic.GetCategoryBreakdown(shopID, period)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func (h *DataHandler) GetOrderTypeBreakdown(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "today"
	}

	data, err := h.logic.GetOrderTypeBreakdown(shopID, period)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func getShopID(r *http.Request) int64 {
	shopID, _ := strconv.ParseInt(r.Header.Get("X-Shop-ID"), 10, 64)
	if shopID == 0 {
		shopID = 1
	}
	return shopID
}
