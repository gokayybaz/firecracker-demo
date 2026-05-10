package storage

import (
	"context"
	"log/slog"

	"firecracker-demo/internal/domain"
)

type Manager interface {
	PrepareRootFS(ctx context.Context, vm *domain.VM) error
	CleanupRootFS(ctx context.Context, vm *domain.VM) error
}

type LocalManager struct {
	logger *slog.Logger
}

func NewLocalManager(logger *slog.Logger) *LocalManager {
	return &LocalManager{logger: logger}
}

func (m *LocalManager) PrepareRootFS(_ context.Context, vm *domain.VM) error {
	m.logger.Info("storage prepare requested", "vm_id", vm.ID)
	return nil
}

func (m *LocalManager) CleanupRootFS(_ context.Context, vm *domain.VM) error {
	m.logger.Info("storage cleanup requested", "vm_id", vm.ID)
	return nil
}
