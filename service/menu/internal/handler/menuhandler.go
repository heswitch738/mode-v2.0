package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"mode-v2/common/response"
	"mode-v2/service/menu/internal/logic"
	"mode-v2/service/menu/internal/svc"
)

type MenuHandler struct {
	svc    *svc.ServiceContext
	logic  *logic.MenuLogic
}

func NewMenuHandler(svc *svc.ServiceContext) *MenuHandler {
	return &MenuHandler{
		svc:   svc,
		logic: logic.NewMenuLogic(svc),
	}
}

// ServeHTTP 路由分发
func (h *MenuHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	// 分类
	case path == "/api/menu/categories" && r.Method == http.MethodGet:
		h.ListCategories(w, r)
	case path == "/api/menu/categories" && r.Method == http.MethodPost:
		h.CreateCategory(w, r)
	case strings.HasPrefix(path, "/api/menu/categories/") && r.Method == http.MethodPut:
		h.UpdateCategory(w, r)
	case strings.HasPrefix(path, "/api/menu/categories/") && r.Method == http.MethodDelete:
		h.DeleteCategory(w, r)

	// 菜品
	case path == "/api/menu/dishes" && r.Method == http.MethodGet:
		h.ListDishes(w, r)
	case path == "/api/menu/dishes" && r.Method == http.MethodPost:
		h.CreateDish(w, r)
	case strings.HasPrefix(path, "/api/menu/dishes/") && r.Method == http.MethodGet:
		h.GetDish(w, r)
	case strings.HasPrefix(path, "/api/menu/dishes/") && r.Method == http.MethodPut:
		h.UpdateDish(w, r)
	case strings.HasPrefix(path, "/api/menu/dishes/") && r.Method == http.MethodDelete:
		h.DeleteDish(w, r)

	// 上传
	case path == "/api/menu/upload" && r.Method == http.MethodPost:
		h.Upload(w, r)

	default:
		response.Fail(w, 404, "not found")
	}
}

// ListCategories 获取分类列表
func (h *MenuHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	categories, err := h.logic.ListCategories(shopID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, categories)
}

// CreateCategory 创建分类
func (h *MenuHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req struct {
		Name string `json:"name"`
		Icon string `json:"icon"`
		Sort int    `json:"sort"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Name == "" {
		response.Fail(w, 400, "name is required")
		return
	}

	category, err := h.logic.CreateCategory(shopID, req.Name, req.Icon, req.Sort)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, category)
}

// UpdateCategory 更新分类
func (h *MenuHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/menu/categories/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}

	var req struct {
		Name   string `json:"name"`
		Icon   string `json:"icon"`
		Sort   int    `json:"sort"`
		Status *int8  `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}

	if err := h.logic.UpdateCategory(id, req.Name, req.Icon, req.Sort, req.Status); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

// DeleteCategory 删除分类
func (h *MenuHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/menu/categories/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.DeleteCategory(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

// ListDishes 获取菜品列表
func (h *MenuHandler) ListDishes(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	categoryID, _ := strconv.ParseInt(r.URL.Query().Get("category_id"), 10, 64)
	status, _ := strconv.Atoi(r.URL.Query().Get("status"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	dishes, total, err := h.logic.ListDishes(shopID, categoryID, int8(status), page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"list":  dishes,
		"total": total,
		"page":  page,
	})
}

// GetDish 获取菜品详情
func (h *MenuHandler) GetDish(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/menu/dishes/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	dish, err := h.logic.GetDish(id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, dish)
}

// CreateDish 创建菜品
func (h *MenuHandler) CreateDish(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req logic.CreateDishReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Name == "" || req.BasePrice <= 0 {
		response.Fail(w, 400, "name and base_price are required")
		return
	}

	dish, err := h.logic.CreateDish(shopID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, dish)
}

// UpdateDish 更新菜品
func (h *MenuHandler) UpdateDish(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/menu/dishes/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req logic.UpdateDishReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.UpdateDish(id, &req); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

// DeleteDish 删除菜品
func (h *MenuHandler) DeleteDish(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/menu/dishes/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.DeleteDish(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

// Upload 菜品图片上传
func (h *MenuHandler) Upload(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(10 << 20) // 10MB max
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Fail(w, 400, "file required")
		return
	}
	defer file.Close()

	uploadDir := "uploads/menu"
	os.MkdirAll(uploadDir, 0755)

	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".png"
	}
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	savePath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(savePath)
	if err != nil {
		response.Error(w, err)
		return
	}
	defer dst.Close()
	io.Copy(dst, file)

	url := "/uploads/menu/" + filename
	response.Ok(w, map[string]string{"url": url})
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
