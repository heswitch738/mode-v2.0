package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"mode-v2/common/constants"
	"mode-v2/common/response"
	"mode-v2/service/pay/internal/logic"
	"mode-v2/service/pay/internal/svc"
)

type PayHandler struct {
	svc   *svc.ServiceContext
	logic *logic.PayLogic
}

func NewPayHandler(svc *svc.ServiceContext) *PayHandler {
	return &PayHandler{
		svc:   svc,
		logic: logic.NewPayLogic(svc),
	}
}

func (h *PayHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	case path == "/api/pay/create" && r.Method == http.MethodPost:
		h.CreatePayment(w, r)
	case path == "/api/pay/notify" && r.Method == http.MethodPost:
		h.NotifyPayment(w, r)
	case strings.HasPrefix(path, "/api/pay/status/") && r.Method == http.MethodGet:
		h.GetPaymentStatus(w, r)
	case path == "/api/pay/channels" && r.Method == http.MethodGet:
		h.ListChannels(w, r)
	case strings.HasPrefix(path, "/api/pay/callback/") && r.Method == http.MethodPost:
		h.HandleCallback(w, r)
	default:
		response.Fail(w, 404, "not found")
	}
}

func (h *PayHandler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req struct {
		OrderNo string  `json:"order_no"`
		Amount  float64 `json:"amount"`
		Channel string  `json:"channel"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.OrderNo == "" {
		response.Fail(w, 400, "order_no required")
		return
	}
	if req.Amount <= 0 {
		response.Fail(w, 400, "amount must be positive")
		return
	}
	if req.Channel == "" {
		response.Fail(w, 400, "channel required")
		return
	}
	if !constants.IsValidPayChannel(req.Channel) {
		response.Fail(w, 400, "invalid channel: "+req.Channel)
		return
	}
	payment, err := h.logic.CreatePayment(req.OrderNo, shopID, req.Amount, req.Channel)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, payment)
}

func (h *PayHandler) NotifyPayment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TransactionNo string `json:"transaction_no"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.TransactionNo == "" {
		response.Fail(w, 400, "transaction_no required")
		return
	}
	if err := h.logic.NotifyPayment(req.TransactionNo); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "payment notified")
}

func (h *PayHandler) GetPaymentStatus(w http.ResponseWriter, r *http.Request) {
	orderNo := extractOrderNo(r.URL.Path, "/api/pay/status/")
	if orderNo == "" {
		response.Fail(w, 400, "order_no required")
		return
	}
	payment, err := h.logic.GetPaymentStatus(orderNo)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, payment)
}

func getShopID(r *http.Request) int64 {
	shopID, _ := strconv.ParseInt(r.Header.Get("X-Shop-ID"), 10, 64)
	if shopID == 0 {
		shopID = 1
	}
	return shopID
}

// ListChannels 查询已启用的支付渠道
func (h *PayHandler) ListChannels(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	channels, err := h.logic.GetEnabledChannels(shopID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, channels)
}

// HandleCallback 支付回调入口（按渠道分发）
func (h *PayHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	channel := strings.TrimPrefix(r.URL.Path, "/api/pay/callback/")
	channel = strings.TrimRight(channel, "/")

	if !constants.IsValidPayChannel(channel) {
		response.Fail(w, 400, "unknown channel: "+channel)
		return
	}

	// 预留：根据 channel 分发到对应的回调处理逻辑
	// TODO: 实现各渠道回调验签和处理
	response.OkMsg(w, "callback received: "+channel)
}

func extractOrderNo(path, prefix string) string {
	orderNo := strings.TrimPrefix(path, prefix)
	orderNo = strings.TrimRight(orderNo, "/")
	return orderNo
}
