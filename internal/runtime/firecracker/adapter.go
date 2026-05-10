package firecracker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"firecracker-demo/internal/domain"
)

type Adapter interface {
	Create(ctx context.Context, vm *domain.VM) error
	Start(ctx context.Context, vm *domain.VM) error
	Stop(ctx context.Context, vm *domain.VM) error
	Delete(ctx context.Context, vm *domain.VM) error
}

type Client struct {
	logger      *slog.Logger
	binaryPath  string
	workspace   string
	httpClient  *http.Client
	processLock sync.Mutex
	processes   map[string]*exec.Cmd
}

func NewClient(logger *slog.Logger, binaryPath, workspace string) *Client {
	return &Client{
		logger:     logger,
		binaryPath: binaryPath,
		workspace:  workspace,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		processes: make(map[string]*exec.Cmd),
	}
}

func (c *Client) Create(ctx context.Context, vm *domain.VM) error {
	if runtime.GOOS != "linux" {
		return errors.New("firecracker runtime requires linux host")
	}

	vmDir := filepath.Join(c.workspace, vm.ID)
	if err := os.MkdirAll(vmDir, 0o755); err != nil {
		return err
	}

	vm.SocketPath = filepath.Join(vmDir, "firecracker.sock")
	_ = os.Remove(vm.SocketPath)

	cmd := exec.CommandContext(ctx, c.binaryPath, "--api-sock", vm.SocketPath)
	cmd.Dir = vmDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start firecracker process: %w", err)
	}

	c.processLock.Lock()
	c.processes[vm.ID] = cmd
	c.processLock.Unlock()

	if err := waitForSocket(ctx, vm.SocketPath); err != nil {
		return err
	}

	if err := c.put(ctx, vm.SocketPath, "/machine-config", map[string]any{
		"vcpu_count":   vm.VCPU,
		"mem_size_mib": vm.MemoryMiB,
		"smt":          false,
	}); err != nil {
		return err
	}
	if err := c.put(ctx, vm.SocketPath, "/boot-source", map[string]any{
		"kernel_image_path": vm.KernelImage,
		"boot_args":         "console=ttyS0 reboot=k panic=1 pci=off",
	}); err != nil {
		return err
	}
	if err := c.put(ctx, vm.SocketPath, "/drives/rootfs", map[string]any{
		"drive_id":       "rootfs",
		"path_on_host":   vm.RootFSImage,
		"is_root_device": true,
		"is_read_only":   false,
	}); err != nil {
		return err
	}
	if vm.TapDevice != "" && vm.GuestMAC != "" {
		if err := c.put(ctx, vm.SocketPath, "/network-interfaces/eth0", map[string]any{
			"iface_id":      "eth0",
			"guest_mac":     vm.GuestMAC,
			"host_dev_name": vm.TapDevice,
		}); err != nil {
			return err
		}
	}

	c.logger.Info("firecracker machine configured", "vm_id", vm.ID, "socket", vm.SocketPath)
	return nil
}

func (c *Client) Start(ctx context.Context, vm *domain.VM) error {
	return c.put(ctx, vm.SocketPath, "/actions", map[string]any{
		"action_type": "InstanceStart",
	})
}

func (c *Client) Stop(ctx context.Context, vm *domain.VM) error {
	return c.put(ctx, vm.SocketPath, "/actions", map[string]any{
		"action_type": "SendCtrlAltDel",
	})
}

func (c *Client) Delete(_ context.Context, vm *domain.VM) error {
	c.processLock.Lock()
	defer c.processLock.Unlock()

	cmd := c.processes[vm.ID]
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		_, _ = cmd.Process.Wait()
	}
	delete(c.processes, vm.ID)
	_ = os.Remove(vm.SocketPath)
	_ = os.RemoveAll(filepath.Join(c.workspace, vm.ID))
	return nil
}

func (c *Client) put(ctx context.Context, socketPath, endpoint string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, "http://localhost"+endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	transport := &http.Transport{
		DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
			return net.Dial("unix", socketPath)
		},
	}
	client := &http.Client{Transport: transport, Timeout: c.httpClient.Timeout}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("firecracker API %s returned status %d", endpoint, resp.StatusCode)
	}
	return nil
}

func waitForSocket(ctx context.Context, socketPath string) error {
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(socketPath); err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out waiting for socket %s", socketPath)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}
