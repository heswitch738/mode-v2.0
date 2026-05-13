package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"mode-v2/common/response"
	"mode-v2/service/notify/internal/logic"
	"mode-v2/service/notify/internal/svc"
)

type NotifyHandler struct {
	svc   *svc.ServiceContext
	logic *logic.NotifyLogic
}

func NewNotifyHandler(svc *svc.ServiceContext) *NotifyHandler {
	return &NotifyHandler{
		svc:   svc,
		logic: logic.NewNotifyLogic(svc),
	}
}

func (h *NotifyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	// 发送通知
	case path == "/api/notify/send" && r.Method == http.MethodPost:
		h.SendNotification(w, r)

	// 通知列表
	case path == "/api/notify/list" && r.Method == http.MethodGet:
		h.ListNotifications(w, r)

	// 标记单条已读
	case strings.HasPrefix(path, "/api/notify/read/") && r.Method == http.MethodPut:
		h.MarkRead(w, r)

	// 标记全部已读
	case path == "/api/notify/read-all" && r.Method == http.MethodPut:
		h.MarkAllRead(w, r)

	// 未读数量
	case path == "/api/notify/unread-count" && r.Method == http.MethodGet:
		h.GetUnreadCount(w, r)

	default:
		response.Fail(w, 404, "not found")
	}
}

func (h *NotifyHandler) SendNotification(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req struct {
		UserID  int64  `json:"user_id"`
		Title   string `json:"title"`
		Content string `json:"content"`
		Type    string `json:"type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Title == "" {
		response.Fail(w, 400, "title required")
		return
	}
	if req.Type == "" {
		req.Type = "system"
	}
	if err := h.logic.SendNotification(shopID, req.UserID, req.Title, req.Content, req.Type); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "sent")
}

func (h *NotifyHandler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	userID := getUserID(r)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	notifications, total, err := h.logic.ListNotifications(shopID, userID, page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"list":  notifications,
		"total": total,
		"page":  page,
	})
}

func (h *NotifyHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/notify/read/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.MarkRead(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "marked")
}

func (h *NotifyHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	userID := getUserID(r)
	if err := h.logic.MarkAllRead(shopID, userID); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "all marked")
}

func (h *NotifyHandler) GetUnreadCount(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	userID := getUserID(r)
	count, err := h.logic.GetUnreadCount(shopID, userID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"count": count,
	})
}

func getShopID(r *http.Request) int64 {
	shopID, _ := strconv.ParseInt(r.Header.Get("X-Shop-ID"), 10, 64)
	if shopID == 0 {
		shopID = 1
	}
	return shopID
}

func getUserID(r *http.Request) int64 {
	userID, _ := strconv.ParseInt(r.Header.Get("X-User-ID"), 10, 64)
	return userID
}

func extractID(path, prefix string) (int64, error) {
	idStr := strings.TrimPrefix(path, prefix)
	idStr = strings.Split(idStr, "/")[0]
	return strconv.ParseInt(idStr, 10, 64)
}
