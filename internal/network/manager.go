package network

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"runtime"
	"strings"

	"firecracker-demo/internal/domain"
)

type Manager interface {
	Setup(ctx context.Context, vm *domain.VM) error
	Teardown(ctx context.Context, vm *domain.VM) error
}

type TapManager struct {
	logger *slog.Logger
	bridge string
	subnet string
}

func NewTapManager(logger *slog.Logger, bridge, subnet string) *TapManager {
	return &TapManager{
		logger: logger,
		bridge: bridge,
		subnet: subnet,
	}
}

func (m *TapManager) Setup(ctx context.Context, vm *domain.VM) error {
	if runtime.GOOS != "linux" {
		return errors.New("tap networking requires linux host")
	}

	tapName := buildTapName(vm.ID)
	if err := m.run(ctx, "ip", "tuntap", "add", "dev", tapName, "mode", "tap"); err != nil {
		return err
	}
	if err := m.run(ctx, "ip", "link", "set", tapName, "master", m.bridge); err != nil {
		return err
	}
	if err := m.run(ctx, "ip", "link", "set", "dev", tapName, "up"); err != nil {
		return err
	}

	vm.TapDevice = tapName
	vm.GuestIP = m.allocateGuestIP(vm.ID)
	vm.GuestMAC = buildGuestMAC(vm.ID)
	m.logger.Info("network configured", "vm_id", vm.ID, "tap", vm.TapDevice, "guest_ip", vm.GuestIP, "bridge", m.bridge)
	return nil
}

func (m *TapManager) Teardown(ctx context.Context, vm *domain.VM) error {
	if runtime.GOOS != "linux" {
		return nil
	}
	if vm.TapDevice == "" {
		return nil
	}
	if err := m.run(ctx, "ip", "link", "del", vm.TapDevice); err != nil {
		return err
	}
	m.logger.Info("network cleaned up", "vm_id", vm.ID, "tap", vm.TapDevice)
	return nil
}

func (m *TapManager) run(ctx context.Context, command string, args ...string) error {
	cmd := exec.CommandContext(ctx, command, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %v failed: %w (%s)", command, args, err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (m *TapManager) allocateGuestIP(vmID string) string {
	parts := strings.Split(m.subnet, ".")
	if len(parts) < 3 {
		return "172.16.0.2"
	}
	prefix := strings.Join(parts[:3], ".")
	suffix := (sumBytes(vmID) % 200) + 10
	return fmt.Sprintf("%s.%d", prefix, suffix)
}

func buildTapName(vmID string) string {
	short := vmID
	if len(short) > 7 {
		short = short[:7]
	}
	return "tap" + short
}

func buildGuestMAC(vmID string) string {
	sum := sumBytes(vmID)
	return fmt.Sprintf("06:FC:%02x:%02x:%02x:%02x", sum&0xff, (sum>>8)&0xff, (sum>>16)&0xff, (sum>>24)&0xff)
}

func sumBytes(in string) int {
	total := 0
	for i := 0; i < len(in); i++ {
		total += int(in[i]) * (i + 1)
	}
	return total
}
