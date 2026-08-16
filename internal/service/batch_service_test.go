package service

import (
	"testing"

	"dyebatch-review/internal/domain"
	"dyebatch-review/internal/repository"
)

func setupService() *BatchService {
	repo := repository.NewMemoryRepository()
	return NewBatchService(repo)
}

// 注册染缸和色批的辅助函数。
func registerBatch(t *testing.T, svc *BatchService, batchID, dyebathID string) {
	t.Helper()
	if _, err := svc.RegisterDyebath(dyebathID, "染缸-"+dyebathID); err != nil {
		t.Fatalf("注册染缸失败: %v", err)
	}
	if _, err := svc.RegisterBatch(batchID, dyebathID); err != nil {
		t.Fatalf("注册色批失败: %v", err)
	}
}

// 添加测量并完成测量、提交复核的辅助函数。
func addMeasureAndSubmit(t *testing.T, svc *BatchService, batchID string, measurements []domain.Measurement) {
	t.Helper()
	for _, m := range measurements {
		if _, err := svc.AddMeasurement(batchID, m); err != nil {
			t.Fatalf("添加测量失败: %v", err)
		}
	}
	if _, err := svc.CompleteMeasuring(batchID); err != nil {
		t.Fatalf("完成测量失败: %v", err)
	}
	if _, err := svc.SubmitReview(batchID); err != nil {
		t.Fatalf("提交复核失败: %v", err)
	}
}

// 测试容差边界：实测值等于标准值 + 容差 不算超差，可批准。
func TestApproveToleranceBoundary(t *testing.T) {
	svc := setupService()
	registerBatch(t, svc, "B001", "D001")

	m1 := domain.Measurement{ID: "M1", StandardValue: 100, MeasuredValue: 105, Tolerance: 5}
	m2 := domain.Measurement{ID: "M2", StandardValue: 100, MeasuredValue: 95, Tolerance: 5}
	addMeasureAndSubmit(t, svc, "B001", []domain.Measurement{m1, m2})

	batch, err := svc.ApproveBatch("B001")
	if err != nil {
		t.Fatalf("边界值应允许批准，但返回错误: %v", err)
	}
	if batch.Status != domain.StatusApproved {
		t.Fatalf("期望状态为 APPROVED，实际 %s", batch.Status)
	}
}

// 测试超差（大于容差）禁止批准。
func TestApproveRejectsOutOfTolerance(t *testing.T) {
	svc := setupService()
	registerBatch(t, svc, "B001", "D001")

	m := domain.Measurement{ID: "M1", StandardValue: 100, MeasuredValue: 106, Tolerance: 5}
	addMeasureAndSubmit(t, svc, "B001", []domain.Measurement{m})

	_, err := svc.ApproveBatch("B001")
	if err == nil {
		t.Fatal("超差测量应拒绝批准")
	}
	if err != domain.ErrOutOfTolerance {
		t.Fatalf("期望 ErrOutOfTolerance，实际 %v", err)
	}
}

// 测试返工隔离：退回后旧测量保留，但不参与新一轮判定。
func TestReworkIsolation(t *testing.T) {
	svc := setupService()
	registerBatch(t, svc, "B001", "D001")

	// 第一轮：一个有超差的测量，提交复核，然后退回。
	m1 := domain.Measurement{ID: "M1", StandardValue: 100, MeasuredValue: 110, Tolerance: 5}
	addMeasureAndSubmit(t, svc, "B001", []domain.Measurement{m1})
	if _, err := svc.ReworkBatch("B001"); err != nil {
		t.Fatalf("退回返工失败: %v", err)
	}

	// 第二轮：新测量不超差。
	m2 := domain.Measurement{ID: "M2", StandardValue: 100, MeasuredValue: 104, Tolerance: 5}
	addMeasureAndSubmit(t, svc, "B001", []domain.Measurement{m2})

	batch, err := svc.ApproveBatch("B001")
	if err != nil {
		t.Fatalf("返工后新测量不超差应可批准: %v", err)
	}
	if batch.Status != domain.StatusApproved {
		t.Fatalf("期望批准，状态 %s", batch.Status)
	}

	// 验证旧测量仍在批次中，并且轮次为1。
	fullBatch, _ := svc.GetBatch("B001")
	foundOld := false
	for _, m := range fullBatch.Measurements {
		if m.ID == "M1" && m.Round == 1 {
			foundOld = true
		}
	}
	if !foundOld {
		t.Fatal("旧测量未保留")
	}
	// 验证当前轮次为2。
	if fullBatch.CurrentRound != 2 {
		t.Fatalf("期望当前轮次为2，实际 %d", fullBatch.CurrentRound)
	}
}

// 测试重复提交复核报错。
func TestDoubleSubmitReview(t *testing.T) {
	svc := setupService()
	registerBatch(t, svc, "B001", "D001")

	m := domain.Measurement{ID: "M1", StandardValue: 100, MeasuredValue: 101, Tolerance: 5}
	addMeasureAndSubmit(t, svc, "B001", []domain.Measurement{m})

	// 第二次提交复核应失败。
	_, err := svc.SubmitReview("B001")
	if err == nil {
		t.Fatal("重复提交复核应报错")
	}
	if err == nil {
		t.Fatal("错误为空")
	}
}

// 测试待复核查询。
func TestListPendingReview(t *testing.T) {
	svc := setupService()
	registerBatch(t, svc, "B001", "D001")
	registerBatch(t, svc, "B002", "D002")

	// B001 提交复核。
	addMeasureAndSubmit(t, svc, "B001", []domain.Measurement{{ID: "M1", StandardValue: 100, MeasuredValue: 101, Tolerance: 5}})
	// B002 仍在测量中。
	if _, err := svc.AddMeasurement("B002", domain.Measurement{ID: "M2", StandardValue: 100, MeasuredValue: 102, Tolerance: 5}); err != nil {
		t.Fatal(err)
	}

	pending, err := svc.ListPendingReview()
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if len(pending) != 1 {
		t.Fatalf("期望1个待复核批次，实际 %d", len(pending))
	}
	if pending[0].ID != "B001" {
		t.Fatalf("期望B001，实际 %s", pending[0].ID)
	}
}

func TestCannotCompleteRoundWithoutMeasurements(t *testing.T) {
	svc := setupService()
	registerBatch(t, svc, "B001", "D001")
	if _, err := svc.CompleteMeasuring("B001"); err != domain.ErrNoMeasurements {
		t.Fatalf("空测量轮次应返回 ErrNoMeasurements，实际 %v", err)
	}
	// 确认状态仍为测量中，未进入可提交复核状态。
	batch, _ := svc.GetBatch("B001")
	if batch.Status != domain.StatusMeasuring {
		t.Fatalf("空轮次完成测量不应改变状态，实际 %s", batch.Status)
	}
}

// 测试返工后新轮次无新测量仍不能完成测量：门禁按"当前轮次"判定，旧轮次测量不计入。
func TestCannotCompleteAfterReworkWithoutNewMeasurements(t *testing.T) {
	svc := setupService()
	registerBatch(t, svc, "B001", "D001")

	// 第一轮：录入测量并提交复核后退回返工。
	m1 := domain.Measurement{ID: "M1", StandardValue: 100, MeasuredValue: 104, Tolerance: 5}
	addMeasureAndSubmit(t, svc, "B001", []domain.Measurement{m1})
	if _, err := svc.ReworkBatch("B001"); err != nil {
		t.Fatalf("退回返工失败: %v", err)
	}

	// 第二轮：未录入任何新测量即尝试完成测量，应被门禁拦截。
	_, err := svc.CompleteMeasuring("B001")
	if err != domain.ErrNoMeasurements {
		t.Fatalf("返工后空轮次应返回 ErrNoMeasurements，实际 %v", err)
	}
	batch, _ := svc.GetBatch("B001")
	if batch.Status != domain.StatusMeasuring {
		t.Fatalf("空轮次完成测量不应改变状态，实际 %s", batch.Status)
	}
}

func TestDuplicateBatchDoesNotOverwriteOriginal(t *testing.T) {
	svc := setupService()
	registerBatch(t, svc, "B001", "D001")
	if _, err := svc.RegisterBatch("B001", "D001"); err != domain.ErrBatchExists {
		t.Fatalf("重复色批 ID 应返回 ErrBatchExists，实际 %v", err)
	}
	batch, _ := svc.GetBatch("B001")
	if batch.DyebathID != "D001" || batch.CurrentRound != 1 {
		t.Fatalf("重复登记不应覆盖原批次，实际 %+v", batch)
	}
}

func TestReturnedBatchMutationDoesNotLeakIntoRepository(t *testing.T) {
	svc := setupService()
	registerBatch(t, svc, "B001", "D001")
	_, _ = svc.AddMeasurement("B001", domain.Measurement{ID: "M1", StandardValue: 100, MeasuredValue: 101, Tolerance: 5})
	batch, _ := svc.GetBatch("B001")
	batch.Measurements[0].MeasuredValue = 999
	stored, _ := svc.GetBatch("B001")
	if stored.Measurements[0].MeasuredValue != 101 {
		t.Fatalf("调用方修改返回值不应污染存储，实际 %+v", stored.Measurements[0])
	}
}
