package service

import (
	"fmt"
	"sync"

	"dyebatch-review/internal/domain"
	"dyebatch-review/internal/repository"
)

// BatchService 提供色批复核业务逻辑。
type BatchService struct {
	repo repository.Repository
	mu   sync.Mutex
}

// NewBatchService 创建服务实例。
func NewBatchService(repo repository.Repository) *BatchService {
	return &BatchService{repo: repo}
}

// RegisterDyebath 登记染缸。
func (s *BatchService) RegisterDyebath(id, name string) (domain.Dyebath, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" || name == "" {
		return domain.Dyebath{}, fmt.Errorf("染缸 ID 和名称不能为空")
	}
	d := domain.Dyebath{ID: id, Name: name}
	if err := s.repo.SaveDyebath(d); err != nil {
		return domain.Dyebath{}, err
	}
	return d, nil
}

// RegisterBatch 登记色批。
func (s *BatchService) RegisterBatch(id, dyebathID string) (domain.Batch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" || dyebathID == "" {
		return domain.Batch{}, fmt.Errorf("色批 ID 和染缸 ID 不能为空")
	}
	if _, err := s.repo.GetDyebath(dyebathID); err != nil {
		return domain.Batch{}, err
	}
	if _, err := s.repo.GetBatch(id); err == nil {
		return domain.Batch{}, domain.ErrBatchExists
	} else if err != domain.ErrBatchNotFound {
		return domain.Batch{}, err
	}
	batch := domain.NewBatch(id, dyebathID)
	if err := s.repo.SaveBatch(*batch); err != nil {
		return domain.Batch{}, err
	}
	return *batch, nil
}

// AddMeasurement 给指定批次添加一条测量。
func (s *BatchService) AddMeasurement(batchID string, m domain.Measurement) (domain.Batch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.repo.GetBatch(batchID)
	if err != nil {
		return domain.Batch{}, err
	}
	if err := batch.AddMeasurement(m); err != nil {
		return domain.Batch{}, err
	}
	if err := s.repo.SaveBatch(batch); err != nil {
		return domain.Batch{}, err
	}
	return batch, nil
}

// CompleteMeasuring 完成测量，将批次置为待复核。
func (s *BatchService) CompleteMeasuring(batchID string) (domain.Batch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.repo.GetBatch(batchID)
	if err != nil {
		return domain.Batch{}, err
	}
	if err := batch.CompleteMeasuring(); err != nil {
		return domain.Batch{}, err
	}
	if err := s.repo.SaveBatch(batch); err != nil {
		return domain.Batch{}, err
	}
	return batch, nil
}

// SubmitReview 提交复核。
func (s *BatchService) SubmitReview(batchID string) (domain.Batch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.repo.GetBatch(batchID)
	if err != nil {
		return domain.Batch{}, err
	}
	if err := batch.SubmitReview(); err != nil {
		return domain.Batch{}, err
	}
	if err := s.repo.SaveBatch(batch); err != nil {
		return domain.Batch{}, err
	}
	return batch, nil
}

// ApproveBatch 批准放行。
func (s *BatchService) ApproveBatch(batchID string) (domain.Batch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.repo.GetBatch(batchID)
	if err != nil {
		return domain.Batch{}, err
	}
	if err := batch.Approve(); err != nil {
		return domain.Batch{}, err
	}
	if err := s.repo.SaveBatch(batch); err != nil {
		return domain.Batch{}, err
	}
	return batch, nil
}

// ReworkBatch 退回返工。
func (s *BatchService) ReworkBatch(batchID string) (domain.Batch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.repo.GetBatch(batchID)
	if err != nil {
		return domain.Batch{}, err
	}
	if err := batch.Rework(); err != nil {
		return domain.Batch{}, err
	}
	if err := s.repo.SaveBatch(batch); err != nil {
		return domain.Batch{}, err
	}
	return batch, nil
}

// ListPendingReview 查询待复核批次。
func (s *BatchService) ListPendingReview() ([]domain.Batch, error) {
	return s.repo.ListBatchesByStatus(domain.StatusReadyForReview)
}

// GetBatch 获取批次详情。
func (s *BatchService) GetBatch(batchID string) (domain.Batch, error) {
	return s.repo.GetBatch(batchID)
}
