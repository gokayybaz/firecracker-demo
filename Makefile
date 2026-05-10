APP_NAME := microvm-api
APP_CMD := ./cmd/api-server
APP_BIN := ./bin/$(APP_NAME)

MICROVM_BRIDGE ?= fcbr0
MICROVM_BRIDGE_CIDR ?= 172.16.0.1/24
MICROVM_SUBNET_PREFIX ?= 172.16.0
FIRECRACKER_WORKSPACE ?= /tmp/microvm
FIRECRACKER_BIN ?= /usr/local/bin/firecracker

.PHONY: help build run host-setup host-clean smoke-test fmt test clean

help:
	@echo "Targets:"
	@echo "  make build        - Build API binary"
	@echo "  make run          - Run API server with env vars"
	@echo "  make host-setup   - Prepare Linux host bridge/NAT for TAP networking"
	@echo "  make host-clean   - Cleanup Linux host bridge/NAT setup"
	@echo "  make smoke-test   - Run health + create/start VM API smoke test"
	@echo "  make fmt          - Format Go files"
	@echo "  make test         - Run tests"
	@echo "  make clean        - Remove build artifacts"

build:
	@mkdir -p bin
	go build -o $(APP_BIN) $(APP_CMD)

run:
	@mkdir -p $(FIRECRACKER_WORKSPACE)
	HTTP_PORT=$${HTTP_PORT:-8080} \
	FIRECRACKER_BIN=$(FIRECRACKER_BIN) \
	FIRECRACKER_WORKSPACE=$(FIRECRACKER_WORKSPACE) \
	MICROVM_BRIDGE=$(MICROVM_BRIDGE) \
	MICROVM_SUBNET_PREFIX=$(MICROVM_SUBNET_PREFIX) \
	go run $(APP_CMD)

host-setup:
	@chmod +x scripts/host-setup.sh
	sudo MICROVM_BRIDGE=$(MICROVM_BRIDGE) \
	MICROVM_BRIDGE_CIDR=$(MICROVM_BRIDGE_CIDR) \
	MICROVM_OUT_IFACE=$${MICROVM_OUT_IFACE:-} \
	./scripts/host-setup.sh

host-clean:
	@chmod +x scripts/host-clean.sh
	sudo MICROVM_BRIDGE=$(MICROVM_BRIDGE) \
	MICROVM_OUT_IFACE=$${MICROVM_OUT_IFACE:-} \
	./scripts/host-clean.sh

smoke-test:
	@chmod +x scripts/smoke-test.sh
	API_BASE=$${API_BASE:-http://localhost:8080} \
	KERNEL_IMAGE=$${KERNEL_IMAGE:-/var/lib/firecracker/vmlinux} \
	ROOTFS_IMAGE=$${ROOTFS_IMAGE:-/var/lib/firecracker/rootfs.ext4} \
	./scripts/smoke-test.sh

fmt:
	gofmt -w $$(go list -f '{{range .GoFiles}}{{$$.Dir}}/{{.}} {{end}}' ./...)

test:
	go test ./...

clean:
	rm -rf ./bin
