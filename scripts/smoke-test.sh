#!/usr/bin/env bash

set -euo pipefail

API_BASE="${API_BASE:-http://localhost:8080}"
KERNEL_IMAGE="${KERNEL_IMAGE:-/var/lib/firecracker/vmlinux}"
ROOTFS_IMAGE="${ROOTFS_IMAGE:-/var/lib/firecracker/rootfs.ext4}"

echo "[1/4] Checking health endpoint"
curl -fsS "${API_BASE}/healthz" >/dev/null
echo "healthz OK"

echo "[2/4] Creating VM"
CREATE_RESPONSE="$(curl -fsS -X POST "${API_BASE}/vms" \
  -H "Content-Type: application/json" \
  -d "{
    \"name\":\"smoke-vm\",
    \"vcpu\":1,
    \"memory_mib\":512,
    \"kernel_image\":\"${KERNEL_IMAGE}\",
    \"rootfs_image\":\"${ROOTFS_IMAGE}\"
  }")"

if command -v jq >/dev/null 2>&1; then
  VM_ID="$(printf '%s' "${CREATE_RESPONSE}" | jq -r '.id')"
else
  VM_ID="$(python3 -c 'import json,sys; print(json.loads(sys.stdin.read())["id"])' <<<"${CREATE_RESPONSE}")"
fi

if [[ -z "${VM_ID}" || "${VM_ID}" == "null" ]]; then
  echo "Failed to parse VM ID from create response:"
  echo "${CREATE_RESPONSE}"
  exit 1
fi
echo "created vm: ${VM_ID}"

echo "[3/4] Starting VM"
curl -fsS -X POST "${API_BASE}/vms/${VM_ID}/start" >/dev/null
echo "start OK"

echo "[4/4] Fetching VM state"
curl -fsS "${API_BASE}/vms/${VM_ID}"
echo
echo "Smoke test completed."
