package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"mode-v2/common/response"
	"mode-v2/service/member/internal/logic"
	"mode-v2/service/member/internal/svc"
)

type MemberHandler struct {
	svc   *svc.ServiceContext
	logic *logic.MemberLogic
}

func NewMemberHandler(svc *svc.ServiceContext) *MemberHandler {
	return &MemberHandler{
		svc:   svc,
		logic: logic.NewMemberLogic(svc),
	}
}

func (h *MemberHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	// 顾客端
	case path == "/api/member/customer/login" && r.Method == http.MethodPost:
		h.CustomerLogin(w, r)
	case path == "/api/member/customer/profile" && r.Method == http.MethodGet:
		h.CustomerProfile(w, r)
	case path == "/api/member/wx/login" && r.Method == http.MethodPost:
		h.WxLogin(w, r)
	case path == "/api/member/wx/phone" && r.Method == http.MethodPost:
		h.WxPhone(w, r)
	// 管理端
	case path == "/api/member/members" && r.Method == http.MethodGet:
		h.ListMembers(w, r)
	case path == "/api/member/members" && r.Method == http.MethodPost:
		h.CreateMember(w, r)
	case matchPath(path, "/api/member/members/") && strings.HasSuffix(path, "/recharge") && r.Method == http.MethodPost:
		h.Recharge(w, r)
	case matchPath(path, "/api/member/members/") && strings.HasSuffix(path, "/points") && r.Method == http.MethodPost:
		h.AddPoints(w, r)
	case matchPath(path, "/api/member/members/") && r.Method == http.MethodGet:
		h.GetMember(w, r)
	case matchPath(path, "/api/member/members/") && r.Method == http.MethodPut:
		h.UpdateMember(w, r)
	case matchPath(path, "/api/member/members/") && r.Method == http.MethodDelete:
		h.DeleteMember(w, r)
	default:
		response.Fail(w, 404, "not found")
	}
}

func (h *MemberHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	keyword := r.URL.Query().Get("keyword")
	level, _ := strconv.Atoi(r.URL.Query().Get("level"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	members, total, err := h.logic.ListMembers(shopID, keyword, level, page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"list":  members,
		"total": total,
		"page":  page,
	})
}

func (h *MemberHandler) GetMember(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/member/members/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	member, err := h.logic.GetMember(id)
	if err != nil {
		response.Fail(w, 404, "会员不存在")
		return
	}
	response.Ok(w, member)
}

func (h *MemberHandler) CreateMember(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req logic.CreateMemberReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Name == "" || req.Phone == "" {
		response.Fail(w, 400, "姓名和手机号不能为空")
		return
	}
	member, err := h.logic.CreateMember(shopID, &req)
	if err != nil {
		response.Fail(w, 400, err.Error())
		return
	}
	response.Ok(w, member)
}

func (h *MemberHandler) UpdateMember(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/member/members/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req logic.UpdateMemberReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.UpdateMember(id, &req); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

func (h *MemberHandler) DeleteMember(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/member/members/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.DeleteMember(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

func (h *MemberHandler) Recharge(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/member/members/")
	idStr = strings.TrimSuffix(idStr, "/recharge")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req logic.RechargeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Amount <= 0 {
		response.Fail(w, 400, "充值金额必须大于0")
		return
	}
	if err := h.logic.Recharge(id, &req); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "充值成功")
}

func (h *MemberHandler) AddPoints(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/member/members/")
	idStr = strings.TrimSuffix(idStr, "/points")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req struct {
		Points int `json:"points"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Points <= 0 {
		response.Fail(w, 400, "积分必须大于0")
		return
	}
	if err := h.logic.AddPoints(id, req.Points); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "积分已增加")
}

// --- 顾客端 ---

func (h *MemberHandler) CustomerLogin(w http.ResponseWriter, r *http.Request) {
	var req logic.CustomerLoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.ShopID == 0 {
		req.ShopID = getShopID(r)
	}
	resp, err := h.logic.CustomerLogin(&req)
	if err != nil {
		response.Fail(w, 400, err.Error())
		return
	}
	response.Ok(w, resp)
}

func (h *MemberHandler) CustomerProfile(w http.ResponseWriter, r *http.Request) {
	memberID, _ := strconv.ParseInt(r.Header.Get("X-Member-ID"), 10, 64)
	if memberID == 0 {
		response.Fail(w, 401, "未登录")
		return
	}
	member, err := h.logic.CustomerProfile(memberID)
	if err != nil {
		response.Fail(w, 404, "会员不存在")
		return
	}
	response.Ok(w, member)
}

func (h *MemberHandler) WxLogin(w http.ResponseWriter, r *http.Request) {
	var req logic.WxLoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.ShopID == 0 {
		req.ShopID = getShopID(r)
	}
	resp, err := h.logic.WxLogin(&req)
	if err != nil {
		response.Fail(w, 400, err.Error())
		return
	}
	response.Ok(w, resp)
}

func (h *MemberHandler) WxPhone(w http.ResponseWriter, r *http.Request) {
	var req logic.WxPhoneReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.ShopID == 0 {
		req.ShopID = getShopID(r)
	}
	resp, err := h.logic.WxPhone(&req)
	if err != nil {
		response.Fail(w, 400, err.Error())
		return
	}
	response.Ok(w, resp)
}

// --- helpers ---

func matchPath(path, prefix string) bool {
	return strings.HasPrefix(path, prefix) && len(path) > len(prefix)
}

func extractID(path, prefix string) (int64, error) {
	idStr := strings.TrimPrefix(path, prefix)
	idStr = strings.Split(idStr, "/")[0]
	return strconv.ParseInt(idStr, 10, 64)
}

func getShopID(r *http.Request) int64 {
	shopID, _ := strconv.ParseInt(r.Header.Get("X-Shop-ID"), 10, 64)
	if shopID == 0 {
		shopID = 1
	}
	return shopID
}
