package domain

import (
	"errors"
	"time"
)

type VMState string

const (
	StateCreating VMState = "CREATING"
	StateCreated  VMState = "CREATED"
	StateRunning  VMState = "RUNNING"
	StateStopping VMState = "STOPPING"
	StateStopped  VMState = "STOPPED"
	StateFailed   VMState = "FAILED"
)

var (
	ErrInvalidTransition = errors.New("invalid state transition")
)

type VM struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	VCPU        int       `json:"vcpu"`
	MemoryMiB   int       `json:"memory_mib"`
	KernelImage string    `json:"kernel_image"`
	RootFSImage string    `json:"rootfs_image"`
	TapDevice   string    `json:"tap_device,omitempty"`
	GuestIP     string    `json:"guest_ip,omitempty"`
	GuestMAC    string    `json:"guest_mac,omitempty"`
	SocketPath  string    `json:"socket_path,omitempty"`
	State       VMState   `json:"state"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (v *VM) Transition(to VMState) error {
	switch v.State {
	case StateCreating:
		if to == StateCreated || to == StateFailed {
			v.State = to
			return nil
		}
	case StateCreated:
		if to == StateRunning || to == StateFailed {
			v.State = to
			return nil
		}
	case StateRunning:
		if to == StateStopping || to == StateFailed {
			v.State = to
			return nil
		}
	case StateStopping:
		if to == StateStopped || to == StateFailed {
			v.State = to
			return nil
		}
	case StateStopped:
		if to == StateRunning || to == StateFailed {
			v.State = to
			return nil
		}
	}

	return ErrInvalidTransition
}
