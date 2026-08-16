package repository

import "dyebatch-review/internal/domain"

// Repository 定义存储接口，使用内存实现。
type Repository interface {
	SaveDyebath(d domain.Dyebath) error
	GetDyebath(id string) (domain.Dyebath, error)
	SaveBatch(b domain.Batch) error
	GetBatch(id string) (domain.Batch, error)
	ListBatchesByStatus(status domain.BatchStatus) ([]domain.Batch, error)
}
