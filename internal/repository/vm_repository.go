package repository

import (
	"context"
	"errors"
	"sync"

	"firecracker-demo/internal/domain"
)

var ErrNotFound = errors.New("vm not found")

type VMRepository interface {
	Create(ctx context.Context, vm domain.VM) error
	Update(ctx context.Context, vm domain.VM) error
	GetByID(ctx context.Context, id string) (domain.VM, error)
	List(ctx context.Context) ([]domain.VM, error)
	Delete(ctx context.Context, id string) error
}

type InMemoryVMRepository struct {
	mu   sync.RWMutex
	data map[string]domain.VM
}

func NewInMemoryVMRepository() *InMemoryVMRepository {
	return &InMemoryVMRepository{
		data: make(map[string]domain.VM),
	}
}

func (r *InMemoryVMRepository) Create(_ context.Context, vm domain.VM) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[vm.ID] = vm
	return nil
}

func (r *InMemoryVMRepository) Update(_ context.Context, vm domain.VM) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[vm.ID]; !ok {
		return ErrNotFound
	}
	r.data[vm.ID] = vm
	return nil
}

func (r *InMemoryVMRepository) GetByID(_ context.Context, id string) (domain.VM, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	vm, ok := r.data[id]
	if !ok {
		return domain.VM{}, ErrNotFound
	}
	return vm, nil
}

func (r *InMemoryVMRepository) List(_ context.Context) ([]domain.VM, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	vms := make([]domain.VM, 0, len(r.data))
	for _, vm := range r.data {
		vms = append(vms, vm)
	}
	return vms, nil
}

func (r *InMemoryVMRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[id]; !ok {
		return ErrNotFound
	}
	delete(r.data, id)
	return nil
}
