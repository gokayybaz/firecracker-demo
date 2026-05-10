#!/usr/bin/env bash

set -euo pipefail

BRIDGE_NAME="${MICROVM_BRIDGE:-fcbr0}"
BRIDGE_CIDR="${MICROVM_BRIDGE_CIDR:-172.16.0.1/24}"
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

if ! command -v sysctl >/dev/null 2>&1; then
  echo "'sysctl' command is required."
  exit 1
fi

echo "[1/4] Enabling IPv4 forwarding"
sysctl -w net.ipv4.ip_forward=1 >/dev/null

if ! ip link show "${BRIDGE_NAME}" >/dev/null 2>&1; then
  echo "[2/4] Creating bridge ${BRIDGE_NAME}"
  ip link add name "${BRIDGE_NAME}" type bridge
else
  echo "[2/4] Bridge ${BRIDGE_NAME} already exists"
fi

if ! ip addr show dev "${BRIDGE_NAME}" | rg -q "${BRIDGE_CIDR%/*}"; then
  echo "[3/4] Assigning address ${BRIDGE_CIDR} to ${BRIDGE_NAME}"
  ip addr add "${BRIDGE_CIDR}" dev "${BRIDGE_NAME}" || true
else
  echo "[3/4] Bridge address already set"
fi

ip link set "${BRIDGE_NAME}" up

if [[ -n "${OUT_IFACE}" ]]; then
  if command -v nft >/dev/null 2>&1; then
    echo "[4/4] Configuring basic NAT with nftables via ${OUT_IFACE}"
    nft list table ip microvm_nat >/dev/null 2>&1 || nft add table ip microvm_nat
    nft list chain ip microvm_nat postrouting >/dev/null 2>&1 || \
      nft add chain ip microvm_nat postrouting '{ type nat hook postrouting priority 100; }'
    nft list ruleset | rg -q "oifname \"${OUT_IFACE}\" masquerade" || \
      nft add rule ip microvm_nat postrouting oifname "${OUT_IFACE}" masquerade
  elif command -v iptables >/dev/null 2>&1; then
    echo "[4/4] Configuring basic NAT with iptables via ${OUT_IFACE}"
    iptables -t nat -C POSTROUTING -o "${OUT_IFACE}" -j MASQUERADE 2>/dev/null || \
      iptables -t nat -A POSTROUTING -o "${OUT_IFACE}" -j MASQUERADE
  else
    echo "[4/4] Skipping NAT: neither nft nor iptables installed."
  fi
else
  echo "[4/4] Skipping NAT (set MICROVM_OUT_IFACE to enable)."
fi

echo "Host setup complete."
echo "Bridge: ${BRIDGE_NAME} (${BRIDGE_CIDR})"
