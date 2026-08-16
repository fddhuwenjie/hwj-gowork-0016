package repository

import (
	"fmt"
	"sync"

	"dyebatch-review/internal/domain"
)

// MemoryRepository 是线程安全的内存存储实现。
type MemoryRepository struct {
	mu       sync.RWMutex
	dyebaths map[string]domain.Dyebath
	batches  map[string]domain.Batch
}

// NewMemoryRepository 创建空的内存存储。
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		dyebaths: make(map[string]domain.Dyebath),
		batches:  make(map[string]domain.Batch),
	}
}

func (r *MemoryRepository) SaveDyebath(d domain.Dyebath) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.dyebaths[d.ID]; exists {
		return domain.ErrDyebathExists
	}
	r.dyebaths[d.ID] = d
	return nil
}

func (r *MemoryRepository) GetDyebath(id string) (domain.Dyebath, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.dyebaths[id]
	if !ok {
		return domain.Dyebath{}, domain.ErrDyebathNotFound
	}
	return d, nil
}

func (r *MemoryRepository) SaveBatch(b domain.Batch) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.batches[b.ID] = cloneBatch(b)
	return nil
}

func (r *MemoryRepository) GetBatch(id string) (domain.Batch, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.batches[id]
	if !ok {
		return domain.Batch{}, domain.ErrBatchNotFound
	}
	return cloneBatch(b), nil
}

func (r *MemoryRepository) ListBatchesByStatus(status domain.BatchStatus) ([]domain.Batch, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []domain.Batch
	for _, b := range r.batches {
		if b.Status == status {
			result = append(result, cloneBatch(b))
		}
	}
	return result, nil
}

func cloneBatch(b domain.Batch) domain.Batch {
	b.Measurements = append([]domain.Measurement(nil), b.Measurements...)
	return b
}

// 确保实现了接口。
var _ Repository = (*MemoryRepository)(nil)

// 用于调试的格式化输出。
func (r *MemoryRepository) String() string {
	return fmt.Sprintf("MemoryRepository{dyebaths:%d, batches:%d}", len(r.dyebaths), len(r.batches))
}
