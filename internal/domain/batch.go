package domain

import (
	"errors"
	"fmt"
	"time"
)

// Batch 表示一个色批，关联一个染缸，包含多轮测量和状态。
type Batch struct {
	ID           string        `json:"id"`
	DyebathID    string        `json:"dyebath_id"`
	Status       BatchStatus   `json:"status"`
	CurrentRound int           `json:"current_round"`
	Measurements []Measurement `json:"measurements"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

// Dyebath 表示一个染缸。
type Dyebath struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// 领域错误定义。
var (
	ErrBatchNotFound       = errors.New("色批不存在")
	ErrDyebathNotFound     = errors.New("染缸不存在")
	ErrInvalidStatus       = errors.New("非法的批次状态转换")
	ErrMeasurementTooMany  = errors.New("当前状态不允许添加测量")
	ErrPendingReviewExists = errors.New("同一批次不能同时存在两个复核轮次")
	ErrOutOfTolerance      = errors.New("存在超差测量，禁止批准放行")
	ErrAlreadyApproved     = errors.New("批次已批准放行")
	ErrAlreadyReworked     = errors.New("批次已退回返工")
	ErrNoMeasurements      = errors.New("当前轮次尚无测量记录")
	ErrInvalidTolerance    = errors.New("容差不能为负数")
	ErrDyebathExists       = errors.New("染缸 ID 已存在")
	ErrBatchExists         = errors.New("色批 ID 已存在")
)

// NewBatch 创建新色批，初始轮次为 1，状态为测量中。
func NewBatch(id, dyebathID string) *Batch {
	now := time.Now()
	return &Batch{
		ID:           id,
		DyebathID:    dyebathID,
		Status:       StatusMeasuring,
		CurrentRound: 1,
		Measurements: []Measurement{},
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// AddMeasurement 添加一条测量记录到当前轮次。
func (b *Batch) AddMeasurement(m Measurement) error {
	if b.Status != StatusMeasuring {
		return ErrMeasurementTooMany
	}
	if m.Tolerance < 0 {
		return ErrInvalidTolerance
	}
	m.BatchID = b.ID
	m.Round = b.CurrentRound
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now()
	}
	b.Measurements = append(b.Measurements, m)
	b.UpdatedAt = time.Now()
	return nil
}

// CompleteMeasuring 完成测量，将状态置为待复核。
func (b *Batch) CompleteMeasuring() error {
	if b.Status != StatusMeasuring {
		return fmt.Errorf("%w: 当前状态 %s", ErrInvalidStatus, b.Status)
	}
	if len(b.CurrentRoundMeasurements()) == 0 {
		return ErrNoMeasurements
	}
	b.Status = StatusReadyForReview
	b.UpdatedAt = time.Now()
	return nil
}

// SubmitReview 提交复核，要求必须是测量完成（待复核）状态。
// 每个轮次只能从测量完成状态提交一次；已处于待复核状态时再次提交将被拒绝，
// 以便调用方识别重复提交。
func (b *Batch) SubmitReview() error {
	if b.Status != StatusReadyForReview {
		return fmt.Errorf("%w: 只有测量完成状态才能提交复核，当前 %s", ErrInvalidStatus, b.Status)
	}
	b.Status = StatusPendingReview
	b.UpdatedAt = time.Now()
	return nil
}

// Approve 批准放行，检查当前轮次所有测量是否超差。
func (b *Batch) Approve() error {
	if b.Status != StatusPendingReview {
		return fmt.Errorf("%w: 当前状态 %s", ErrInvalidStatus, b.Status)
	}
	for _, m := range b.Measurements {
		if m.Round == b.CurrentRound && m.IsOutOfTolerance() {
			return ErrOutOfTolerance
		}
	}
	b.Status = StatusApproved
	b.UpdatedAt = time.Now()
	return nil
}

// Rework 退回返工，结束当前轮次，轮次加一，状态置为测量中。
func (b *Batch) Rework() error {
	if b.Status != StatusPendingReview {
		return fmt.Errorf("%w: 当前状态 %s", ErrInvalidStatus, b.Status)
	}
	b.CurrentRound++
	b.Status = StatusMeasuring
	b.UpdatedAt = time.Now()
	return nil
}

// CurrentRoundMeasurements 返回当前轮次的测量（新轮次只包含新测量）。
func (b *Batch) CurrentRoundMeasurements() []Measurement {
	var result []Measurement
	for _, m := range b.Measurements {
		if m.Round == b.CurrentRound {
			result = append(result, m)
		}
	}
	return result
}
