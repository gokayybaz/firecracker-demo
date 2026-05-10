package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"firecracker-demo/internal/domain"
	"firecracker-demo/internal/network"
	"firecracker-demo/internal/repository"
	"firecracker-demo/internal/runtime/firecracker"
	"firecracker-demo/internal/storage"
)

var ErrInvalidRequest = errors.New("invalid vm request")

type CreateVMRequest struct {
	Name        string `json:"name"`
	VCPU        int    `json:"vcpu"`
	MemoryMiB   int    `json:"memory_mib"`
	KernelImage string `json:"kernel_image"`
	RootFSImage string `json:"rootfs_image"`
}

type VMService struct {
	repo    repository.VMRepository
	runtime firecracker.Adapter
	network network.Manager
	storage storage.Manager
}

func NewVMService(
	repo repository.VMRepository,
	runtime firecracker.Adapter,
	network network.Manager,
	storage storage.Manager,
) *VMService {
	return &VMService{
		repo:    repo,
		runtime: runtime,
		network: network,
		storage: storage,
	}
}

func (s *VMService) Create(ctx context.Context, req CreateVMRequest) (domain.VM, error) {
	if req.Name == "" || req.VCPU < 1 || req.MemoryMiB < 128 || req.KernelImage == "" || req.RootFSImage == "" {
		return domain.VM{}, ErrInvalidRequest
	}

	now := time.Now().UTC()
	vm := domain.VM{
		ID:          fmt.Sprintf("vm_%d", now.UnixNano()),
		Name:        req.Name,
		VCPU:        req.VCPU,
		MemoryMiB:   req.MemoryMiB,
		KernelImage: req.KernelImage,
		RootFSImage: req.RootFSImage,
		State:       domain.StateCreating,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, vm); err != nil {
		return domain.VM{}, err
	}
	if err := s.storage.PrepareRootFS(ctx, &vm); err != nil {
		return domain.VM{}, err
	}
	if err := s.network.Setup(ctx, &vm); err != nil {
		return domain.VM{}, err
	}
	if err := s.runtime.Create(ctx, &vm); err != nil {
		return domain.VM{}, err
	}
	if err := vm.Transition(domain.StateCreated); err != nil {
		return domain.VM{}, err
	}
	vm.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, vm); err != nil {
		return domain.VM{}, err
	}
	return vm, nil
}

func (s *VMService) Start(ctx context.Context, id string) (domain.VM, error) {
	vm, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.VM{}, err
	}
	if err := vm.Transition(domain.StateRunning); err != nil {
		return domain.VM{}, err
	}
	if err := s.runtime.Start(ctx, &vm); err != nil {
		return domain.VM{}, err
	}
	vm.UpdatedAt = time.Now().UTC()
	return vm, s.repo.Update(ctx, vm)
}

func (s *VMService) Stop(ctx context.Context, id string) (domain.VM, error) {
	vm, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.VM{}, err
	}
	if err := vm.Transition(domain.StateStopping); err != nil {
		return domain.VM{}, err
	}
	if err := s.runtime.Stop(ctx, &vm); err != nil {
		return domain.VM{}, err
	}
	if err := vm.Transition(domain.StateStopped); err != nil {
		return domain.VM{}, err
	}
	vm.UpdatedAt = time.Now().UTC()
	return vm, s.repo.Update(ctx, vm)
}

func (s *VMService) Delete(ctx context.Context, id string) error {
	vm, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if vm.State == domain.StateRunning {
		return errors.New("stop vm before deleting")
	}
	if err := s.runtime.Delete(ctx, &vm); err != nil {
		return err
	}
	if err := s.network.Teardown(ctx, &vm); err != nil {
		return err
	}
	if err := s.storage.CleanupRootFS(ctx, &vm); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *VMService) Get(ctx context.Context, id string) (domain.VM, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *VMService) List(ctx context.Context) ([]domain.VM, error) {
	return s.repo.List(ctx)
}
