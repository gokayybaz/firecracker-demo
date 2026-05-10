#!/usr/bin/env bash

set -euo pipefail

BRIDGE_NAME="${MICROVM_BRIDGE:-fcbr0}"
OUT_IFACE="${MICROVM_OUT_IFACE:-}"

if [[ "$(uname -s)" != "Linux" ]]; then
  echo "This script must run on Linux."
  exit 1
fi

if [[ "${EUID}" -ne 0 ]]; then
  echo "Run as root (sudo)."
  exit 1
fi

if ! command -v ip >/dev/null 2>&1; then
  echo "'ip' command is required (iproute2)."
  exit 1
fi

echo "[1/3] Removing bridge ${BRIDGE_NAME} (if exists)"
if ip link show "${BRIDGE_NAME}" >/dev/null 2>&1; then
  ip link set "${BRIDGE_NAME}" down || true
  ip link del "${BRIDGE_NAME}" type bridge || true
else
  echo "Bridge ${BRIDGE_NAME} not found, skipping."
fi

echo "[2/3] Removing NAT rule/table (if configured)"
if [[ -n "${OUT_IFACE}" ]]; then
  if command -v nft >/dev/null 2>&1; then
    nft list table ip microvm_nat >/dev/null 2>&1 && nft delete table ip microvm_nat || true
  elif command -v iptables >/dev/null 2>&1; then
    iptables -t nat -C POSTROUTING -o "${OUT_IFACE}" -j MASQUERADE 2>/dev/null && \
      iptables -t nat -D POSTROUTING -o "${OUT_IFACE}" -j MASQUERADE || true
  fi
else
  echo "MICROVM_OUT_IFACE empty, skipping NAT cleanup."
fi

echo "[3/3] Done."
echo "Host networking cleanup complete."
