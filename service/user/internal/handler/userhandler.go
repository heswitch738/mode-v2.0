package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"mode-v2/common/captcha"
	"mode-v2/common/response"
	"mode-v2/service/user/internal/logic"
	"mode-v2/service/user/internal/svc"
)

type UserHandler struct {
	svc   *svc.ServiceContext
	logic *logic.UserLogic
}

func NewUserHandler(svc *svc.ServiceContext) *UserHandler {
	return &UserHandler{
		svc:   svc,
		logic: logic.NewUserLogic(svc),
	}
}

// ServeHTTP 路由分发
func (h *UserHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	// 验证码（无需鉴权）
	case path == "/api/user/captcha" && r.Method == http.MethodGet:
		h.GetCaptcha(w, r)

	// 登录（无需鉴权）
	case path == "/api/user/login" && r.Method == http.MethodPost:
		h.Login(w, r)

	// 注册（无需鉴权）
	case path == "/api/user/register" && r.Method == http.MethodPost:
		h.Register(w, r)

	// 当前用户信息
	case path == "/api/user/profile" && r.Method == http.MethodGet:
		h.GetProfile(w, r)

	// 用户管理
	case path == "/api/user/users" && r.Method == http.MethodGet:
		h.ListUsers(w, r)
	case path == "/api/user/users" && r.Method == http.MethodPost:
		h.CreateUser(w, r)
	case matchPath(path, "/api/user/users/") && strings.HasSuffix(path, "/password") && r.Method == http.MethodPut:
		h.ChangePassword(w, r)
	case matchPath(path, "/api/user/users/") && r.Method == http.MethodPut:
		h.UpdateUser(w, r)
	case matchPath(path, "/api/user/users/") && r.Method == http.MethodDelete:
		h.DeleteUser(w, r)

	// 权限管理
	case path == "/api/user/permissions" && r.Method == http.MethodGet:
		h.GetAllPermissions(w, r)
	case matchPath(path, "/api/user/permissions/") && r.Method == http.MethodGet:
		h.GetPermissions(w, r)
	case matchPath(path, "/api/user/permissions/") && r.Method == http.MethodPut:
		h.SetPermissions(w, r)

	// 考勤管理
	case path == "/api/user/attendance/clock-in" && r.Method == http.MethodPost:
		h.ClockIn(w, r)
	case path == "/api/user/attendance/clock-out" && r.Method == http.MethodPost:
		h.ClockOut(w, r)
	case path == "/api/user/attendance" && r.Method == http.MethodGet:
		h.ListAttendance(w, r)
	case path == "/api/user/attendance/summary" && r.Method == http.MethodGet:
		h.AttendanceSummary(w, r)

	// 系统设置
	case matchPath(path, "/api/user/settings/") && r.Method == http.MethodGet:
		h.GetSetting(w, r)
	case matchPath(path, "/api/user/settings/") && r.Method == http.MethodPut:
		h.SaveSetting(w, r)

	default:
		response.Fail(w, 404, "not found")
	}
}

func (h *UserHandler) GetCaptcha(w http.ResponseWriter, r *http.Request) {
	id, b64 := captcha.Generate()
	response.Ok(w, map[string]interface{}{
		"captcha_id": id,
		"image":      b64,
	})
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req logic.LoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// 兼容 form 格式
		req.Username = r.FormValue("username")
		req.Password = r.FormValue("password")
	}
	if req.Username == "" || req.Password == "" {
		response.Fail(w, 400, "用户名和密码不能为空")
		return
	}
	if req.CaptchaID == "" || req.CaptchaCode == "" {
		response.Fail(w, 400, "请输入验证码")
		return
	}
	if !captcha.Verify(req.CaptchaID, req.CaptchaCode) {
		response.Fail(w, 400, "验证码错误")
		return
	}

	result, err := h.logic.Login(&req, h.svc.Config.JwtAuth.Secret, h.svc.Config.JwtAuth.Expire)
	if err != nil {
		response.Fail(w, 401, err.Error())
		return
	}
	response.Ok(w, result)
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req logic.RegisterReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Username == "" || req.Password == "" {
		response.Fail(w, 400, "用户名和密码不能为空")
		return
	}
	if req.CaptchaID == "" || req.CaptchaCode == "" {
		response.Fail(w, 400, "请输入验证码")
		return
	}
	if !captcha.Verify(req.CaptchaID, req.CaptchaCode) {
		response.Fail(w, 400, "验证码错误")
		return
	}
	if len(req.Username) < 3 {
		response.Fail(w, 400, "用户名至少3个字符")
		return
	}
	if len(req.Password) < 6 {
		response.Fail(w, 400, "密码至少6位")
		return
	}

	result, err := h.logic.Register(shopID, &req)
	if err != nil {
		response.Fail(w, 400, err.Error())
		return
	}
	response.Ok(w, result)
}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == 0 {
		response.Fail(w, 401, "未登录")
		return
	}

	user, err := h.logic.GetProfile(userID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, user)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	users, total, err := h.logic.ListUsers(shopID, page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"list":  users,
		"total": total,
		"page":  page,
	})
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req logic.CreateUserReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Username == "" || req.Password == "" {
		response.Fail(w, 400, "用户名和密码不能为空")
		return
	}

	user, err := h.logic.CreateUser(shopID, &req)
	if err != nil {
		response.Fail(w, 400, err.Error())
		return
	}
	response.Ok(w, user)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/user/users/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req logic.UpdateUserReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.UpdateUser(id, &req); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/user/users/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.DeleteUser(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	// 路径: /api/user/users/{id}/password
	path := strings.TrimPrefix(r.URL.Path, "/api/user/users/")
	path = strings.TrimSuffix(path, "/password")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}

	var req logic.ChangePasswordReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.OldPassword == "" || req.NewPassword == "" {
		response.Fail(w, 400, "密码不能为空")
		return
	}

	if err := h.logic.ChangePassword(id, &req); err != nil {
		response.Fail(w, 400, err.Error())
		return
	}
	response.OkMsg(w, "密码已修改")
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

func getUserID(r *http.Request) int64 {
	userID, _ := strconv.ParseInt(r.Header.Get("X-User-ID"), 10, 64)
	return userID
}

func (h *UserHandler) GetPermissions(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	role := strings.TrimPrefix(r.URL.Path, "/api/user/permissions/")
	if role == "" {
		response.Fail(w, 400, "role is required")
		return
	}
	paths, err := h.logic.GetPermissions(shopID, role)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, paths)
}

func (h *UserHandler) SetPermissions(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	role := strings.TrimPrefix(r.URL.Path, "/api/user/permissions/")
	if role == "" {
		response.Fail(w, 400, "role is required")
		return
	}
	var req struct {
		MenuPaths []string `json:"menu_paths"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.SetPermissions(shopID, role, req.MenuPaths); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "权限已更新")
}

func (h *UserHandler) GetAllPermissions(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	result, err := h.logic.GetAllPermissions(shopID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, result)
}

func (h *UserHandler) GetSetting(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	key := strings.TrimPrefix(r.URL.Path, "/api/user/settings/")
	if key == "" {
		response.Fail(w, 400, "key required")
		return
	}
	data, err := h.logic.GetSetting(shopID, key)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}

func (h *UserHandler) SaveSetting(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	key := strings.TrimPrefix(r.URL.Path, "/api/user/settings/")
	if key == "" {
		response.Fail(w, 400, "key required")
		return
	}
	var value interface{}
	if err := json.NewDecoder(r.Body).Decode(&value); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.SaveSetting(shopID, key, value); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "saved")
}

func (h *UserHandler) ClockIn(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	userID := getUserID(r)
	if err := h.logic.ClockIn(shopID, userID); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "签到成功")
}

func (h *UserHandler) ClockOut(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	userID := getUserID(r)
	if err := h.logic.ClockOut(shopID, userID); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "签退成功")
}

func (h *UserHandler) ListAttendance(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	userID, _ := strconv.ParseInt(r.URL.Query().Get("user_id"), 10, 64)
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page <= 0 { page = 1 }
	if pageSize <= 0 { pageSize = 20 }

	records, total, err := h.logic.ListAttendance(shopID, userID, startDate, endDate, page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"list":  records,
		"total": total,
		"page":  page,
	})
}

func (h *UserHandler) AttendanceSummary(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	data, err := h.logic.GetAttendanceSummary(shopID, month)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, data)
}
