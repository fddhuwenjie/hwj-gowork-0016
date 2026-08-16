package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"dyebatch-review/internal/domain"
	"dyebatch-review/internal/service"
)

// Handler 封装 HTTP 路由和服务。
type Handler struct {
	svc *service.BatchService
}

// NewHandler 创建 HTTP 处理器。
func NewHandler(svc *service.BatchService) *Handler {
	return &Handler{svc: svc}
}

// ServeHTTP 实现 http.Handler 接口，进行路由分发。
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/api/dyebaths":
		h.registerDyebath(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/api/batches":
		h.registerBatch(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/batches/") && strings.HasSuffix(r.URL.Path, "/measurements"):
		h.addMeasurement(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/batches/") && strings.HasSuffix(r.URL.Path, "/complete-measuring"):
		h.completeMeasuring(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/batches/") && strings.HasSuffix(r.URL.Path, "/submit-review"):
		h.submitReview(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/batches/") && strings.HasSuffix(r.URL.Path, "/approve"):
		h.approveBatch(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/api/batches/") && strings.HasSuffix(r.URL.Path, "/rework"):
		h.reworkBatch(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/api/batches/pending-review":
		h.listPendingReview(w, r)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/batches/"):
		h.getBatch(w, r)
	default:
		h.writeError(w, http.StatusNotFound, "接口不存在")
	}
}

// 辅助函数：解析 JSON 请求体。
func decodeJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

// 辅助函数：从 URL 路径中提取批次 ID。
func extractBatchID(path string) string {
	// 路径形如 /api/batches/{id}/xxx 或 /api/batches/{id}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 3 && parts[0] == "api" && parts[1] == "batches" {
		return parts[2]
	}
	return ""
}

// 写成功响应。
func (h *Handler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// 写错误响应。
func (h *Handler) writeError(w http.ResponseWriter, status int, msg string) {
	h.writeJSON(w, status, map[string]string{"error": msg})
}

// 注册染缸。
func (h *Handler) registerDyebath(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	d, err := h.svc.RegisterDyebath(req.ID, req.Name)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, d)
}

// 注册色批。
func (h *Handler) registerBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID        string `json:"id"`
		DyebathID string `json:"dyebath_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	b, err := h.svc.RegisterBatch(req.ID, req.DyebathID)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusCreated, b)
}

// 添加测量。
func (h *Handler) addMeasurement(w http.ResponseWriter, r *http.Request) {
	batchID := extractBatchID(r.URL.Path)
	if batchID == "" {
		h.writeError(w, http.StatusBadRequest, "缺少批次 ID")
		return
	}
	var req domain.Measurement
	if err := decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "请求体格式错误")
		return
	}
	// 允许客户端提供 ID，如果未提供则自动生成。
	if req.ID == "" {
		req.ID = generateID()
	}
	batch, err := h.svc.AddMeasurement(batchID, req)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, batch)
}

// 完成测量。
func (h *Handler) completeMeasuring(w http.ResponseWriter, r *http.Request) {
	batchID := extractBatchID(r.URL.Path)
	if batchID == "" {
		h.writeError(w, http.StatusBadRequest, "缺少批次 ID")
		return
	}
	batch, err := h.svc.CompleteMeasuring(batchID)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, batch)
}

// 提交复核。
func (h *Handler) submitReview(w http.ResponseWriter, r *http.Request) {
	batchID := extractBatchID(r.URL.Path)
	if batchID == "" {
		h.writeError(w, http.StatusBadRequest, "缺少批次 ID")
		return
	}
	batch, err := h.svc.SubmitReview(batchID)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, batch)
}

// 批准放行。
func (h *Handler) approveBatch(w http.ResponseWriter, r *http.Request) {
	batchID := extractBatchID(r.URL.Path)
	if batchID == "" {
		h.writeError(w, http.StatusBadRequest, "缺少批次 ID")
		return
	}
	batch, err := h.svc.ApproveBatch(batchID)
	if err != nil {
		if errors.Is(err, domain.ErrOutOfTolerance) {
			h.writeError(w, http.StatusUnprocessableEntity, err.Error())
		} else {
			h.writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	h.writeJSON(w, http.StatusOK, batch)
}

// 退回返工。
func (h *Handler) reworkBatch(w http.ResponseWriter, r *http.Request) {
	batchID := extractBatchID(r.URL.Path)
	if batchID == "" {
		h.writeError(w, http.StatusBadRequest, "缺少批次 ID")
		return
	}
	batch, err := h.svc.ReworkBatch(batchID)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, batch)
}

// 查询待复核批次。
func (h *Handler) listPendingReview(w http.ResponseWriter, r *http.Request) {
	batches, err := h.svc.ListPendingReview()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, batches)
}

// 获取批次详情。
func (h *Handler) getBatch(w http.ResponseWriter, r *http.Request) {
	batchID := strings.TrimPrefix(r.URL.Path, "/api/batches/")
	if batchID == "" || strings.Contains(batchID, "/") {
		h.writeError(w, http.StatusBadRequest, "缺少批次 ID")
		return
	}
	batch, err := h.svc.GetBatch(batchID)
	if err != nil {
		h.writeError(w, http.StatusNotFound, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, batch)
}

// 简单的 ID 生成器，实际项目应使用 UUID，这里用时间戳+随机数简化。
func generateID() string {
	return fmt.Sprintf("m-%d", time.Now().UnixNano())
}
