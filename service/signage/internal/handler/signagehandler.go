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
	"mode-v2/service/signage/internal/logic"
	"mode-v2/service/signage/internal/svc"
)

type SignageHandler struct {
	svc   *svc.ServiceContext
	logic *logic.SignageLogic
}

func NewSignageHandler(svc *svc.ServiceContext) *SignageHandler {
	return &SignageHandler{
		svc:   svc,
		logic: logic.NewSignageLogic(svc),
	}
}

// ServeHTTP 管理接口路由
func (h *SignageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	// 招牌 CRUD
	case path == "/api/signage/signs" && r.Method == http.MethodGet:
		h.ListSigns(w, r)
	case path == "/api/signage/signs" && r.Method == http.MethodPost:
		h.CreateSign(w, r)
	case matchPath(path, "/api/signage/signs/") && !containsSub(path, "/slides") && r.Method == http.MethodGet:
		h.GetSign(w, r)
	case matchPath(path, "/api/signage/signs/") && !containsSub(path, "/slides") && r.Method == http.MethodPut:
		h.UpdateSign(w, r)
	case matchPath(path, "/api/signage/signs/") && !containsSub(path, "/slides") && r.Method == http.MethodDelete:
		h.DeleteSign(w, r)

	// 内容项 CRUD
	case containsSub(path, "/slides") && r.Method == http.MethodGet:
		h.ListSlides(w, r)
	case containsSub(path, "/slides") && r.Method == http.MethodPost:
		h.CreateSlide(w, r)
	case containsSub(path, "/slides/") && r.Method == http.MethodPut:
		h.UpdateSlide(w, r)
	case containsSub(path, "/slides/") && r.Method == http.MethodDelete:
		h.DeleteSlide(w, r)

	default:
		response.Fail(w, 404, "not found")
	}
}

// Display 公开接口，供大屏端调用
func (h *SignageHandler) Display(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/signage/display/")
	idStr = strings.Trim(idStr, "/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}

	sign, err := h.logic.GetSignWithSlides(id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, sign)
}

func (h *SignageHandler) ListSigns(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	signs, total, err := h.logic.ListSigns(shopID, page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, map[string]interface{}{
		"list":  signs,
		"total": total,
		"page":  page,
	})
}

func (h *SignageHandler) CreateSign(w http.ResponseWriter, r *http.Request) {
	shopID := getShopID(r)
	var req logic.CreateSignReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if req.Name == "" {
		response.Fail(w, 400, "name is required")
		return
	}

	sign, err := h.logic.CreateSign(shopID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, sign)
}

func (h *SignageHandler) GetSign(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/signage/signs/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	sign, err := h.logic.GetSignWithSlides(id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, sign)
}

func (h *SignageHandler) UpdateSign(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/signage/signs/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	var req logic.UpdateSignReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.UpdateSign(id, &req); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

func (h *SignageHandler) DeleteSign(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/signage/signs/")
	if err != nil {
		response.Fail(w, 400, "invalid id")
		return
	}
	if err := h.logic.DeleteSign(id); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

func (h *SignageHandler) ListSlides(w http.ResponseWriter, r *http.Request) {
	signID, err := extractID(r.URL.Path, "/api/signage/signs/")
	if err != nil {
		response.Fail(w, 400, "invalid sign id")
		return
	}
	// 去掉 /slides 后缀取真正的 signID
	idStr := strings.TrimPrefix(r.URL.Path, "/api/signage/signs/")
	idStr = strings.Split(idStr, "/")[0]
	signID, _ = strconv.ParseInt(idStr, 10, 64)

	slides, err := h.logic.ListSlides(signID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, slides)
}

func (h *SignageHandler) CreateSlide(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/signage/signs/")
	idStr = strings.Split(idStr, "/")[0]
	signID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid sign id")
		return
	}

	var req logic.CreateSlideReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}

	slide, err := h.logic.CreateSlide(signID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Ok(w, slide)
}

func (h *SignageHandler) UpdateSlide(w http.ResponseWriter, r *http.Request) {
	// 路径: /api/signage/signs/{id}/slides/{sid}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/signage/signs/"), "/")
	if len(parts) < 3 {
		response.Fail(w, 400, "invalid path")
		return
	}
	slideID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid slide id")
		return
	}

	var req logic.UpdateSlideReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Fail(w, 400, "invalid request")
		return
	}
	if err := h.logic.UpdateSlide(slideID, &req); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "updated")
}

func (h *SignageHandler) DeleteSlide(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/signage/signs/"), "/")
	if len(parts) < 3 {
		response.Fail(w, 400, "invalid path")
		return
	}
	slideID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		response.Fail(w, 400, "invalid slide id")
		return
	}
	if err := h.logic.DeleteSlide(slideID); err != nil {
		response.Error(w, err)
		return
	}
	response.OkMsg(w, "deleted")
}

// Upload 图片上传
func (h *SignageHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Fail(w, 405, "method not allowed")
		return
	}

	r.ParseMultipartForm(10 << 20) // 10MB max
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Fail(w, 400, "file required")
		return
	}
	defer file.Close()

	// 确保上传目录存在
	uploadDir := "uploads/signage"
	os.MkdirAll(uploadDir, 0755)

	// 生成唯一文件名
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

	url := "/uploads/signage/" + filename
	response.Ok(w, map[string]string{"url": url})
}

// --- helpers ---

func matchPath(path, prefix string) bool {
	return strings.HasPrefix(path, prefix) && len(path) > len(prefix)
}

func containsSub(path, sub string) bool {
	after := strings.TrimPrefix(path, "/api/signage/signs/")
	return strings.Contains(after, sub)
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
