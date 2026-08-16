package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"dyebatch-review/internal/domain"
	"dyebatch-review/internal/repository"
	"dyebatch-review/internal/service"
)

func newTestHandler() *Handler {
	repo := repository.NewMemoryRepository()
	svc := service.NewBatchService(repo)
	return NewHandler(svc)
}

func performRequest(h *Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	var reqBody bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&reqBody).Encode(body); err != nil {
			panic(err)
		}
	}
	req := httptest.NewRequest(method, path, &reqBody)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// 测试 HTTP 层的待复核查询和基本流程。
func TestHTTPPendingReviewAndApprove(t *testing.T) {
	h := newTestHandler()

	// 注册染缸
	w := performRequest(h, "POST", "/api/dyebaths", map[string]string{"id": "D001", "name": "染缸1"})
	if w.Code != http.StatusCreated {
		t.Fatalf("注册染缸状态码 %d", w.Code)
	}

	// 注册色批
	w = performRequest(h, "POST", "/api/batches", map[string]string{"id": "B001", "dyebath_id": "D001"})
	if w.Code != http.StatusCreated {
		t.Fatalf("注册色批状态码 %d", w.Code)
	}

	// 添加测量
	w = performRequest(h, "POST", "/api/batches/B001/measurements", domain.Measurement{
		ID:            "M1",
		StandardValue: 100,
		MeasuredValue: 104,
		Tolerance:     5,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("添加测量状态码 %d", w.Code)
	}

	// 完成测量
	w = performRequest(h, "POST", "/api/batches/B001/complete-measuring", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("完成测量状态码 %d", w.Code)
	}

	// 提交复核
	w = performRequest(h, "POST", "/api/batches/B001/submit-review", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("提交复核状态码 %d", w.Code)
	}

	// 查询待复核
	w = performRequest(h, "GET", "/api/batches/pending-review", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("查询待复核状态码 %d", w.Code)
	}
	var pending []domain.Batch
	if err := json.Unmarshal(w.Body.Bytes(), &pending); err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}
	if len(pending) != 1 || pending[0].ID != "B001" {
		t.Fatalf("待复核列表不正确: %+v", pending)
	}

	// 批准放行
	w = performRequest(h, "POST", "/api/batches/B001/approve", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("批准状态码 %d, body: %s", w.Code, w.Body.String())
	}
}

// 测试 HTTP 层超差批准被拒。
func TestHTTPApproveRejectOutOfTolerance(t *testing.T) {
	h := newTestHandler()
	performRequest(h, "POST", "/api/dyebaths", map[string]string{"id": "D001", "name": "染缸1"})
	performRequest(h, "POST", "/api/batches", map[string]string{"id": "B001", "dyebath_id": "D001"})
	performRequest(h, "POST", "/api/batches/B001/measurements", domain.Measurement{
		ID:            "M1",
		StandardValue: 100,
		MeasuredValue: 110,
		Tolerance:     5,
	})
	performRequest(h, "POST", "/api/batches/B001/complete-measuring", nil)
	performRequest(h, "POST", "/api/batches/B001/submit-review", nil)
	w := performRequest(h, "POST", "/api/batches/B001/approve", nil)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("超差批准应返回 422，实际 %d, body: %s", w.Code, w.Body.String())
	}
}
