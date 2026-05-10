# Firecracker MicroVM API (Go)

Go ile yazılmış bu servis, Firecracker microVM'leri lifecycle bazlı yönetmek için başlangıç seviyesinde bir control-plane sunar. Mevcut sürüm, mimari iskelet + TAP/bridge network + Firecracker Unix socket entegrasyonu içerir.

## 1) Amaç ve Kapsam

- Firecracker süreçlerini API üzerinden yönetmek (`create`, `start`, `stop`, `delete`)
- VM başına TAP interface oluşturup bridge'e bağlamak
- Firecracker API socket üzerinden makine konfigürasyonu yapmak
- Operasyonel başlangıç için script ve make hedefleri sağlamak

Bu repo bir **bootstrap** sürümüdür; production için persistence, queue, authz ve güçlü IPAM gibi parçalar sonraki adımda genişletilmelidir.

## 2) Yüksek Seviye Mimari

- `cmd/api-server`: uygulama giriş noktası
- `internal/api`: HTTP route ve handler katmanı
- `internal/service`: iş kuralları ve VM lifecycle orkestrasyonu
- `internal/domain`: VM modeli + state transition
- `internal/runtime/firecracker`: Firecracker process + Unix socket API adapter'ı
- `internal/network`: TAP ve bridge yönetimi
- `internal/storage`: rootfs hazırlama/temizleme noktası
- `internal/repository`: in-memory VM repository
- `pkg/config`, `pkg/logger`: ortak altyapı

### VM Lifecycle

Serviste VM state akışı:

`CREATING -> CREATED -> RUNNING -> STOPPING -> STOPPED`

Geçersiz state geçişleri domain katmanında engellenir.

## 3) Gereksinimler

- Linux host (Firecracker + TAP için zorunlu)
- `firecracker` binary (`/usr/local/bin/firecracker` varsayılan)
- `ip` komutu (`iproute2`)
- Bridge/NAT setup için root yetkisi (`sudo`)
- Opsiyonel NAT için `nft` veya `iptables`
- Smoke test için opsiyonel `jq` (yoksa `python3` fallback var)

## 4) Hızlı Başlangıç

### 4.1 Host network hazırlığı

```bash
make host-setup MICROVM_OUT_IFACE=eth0
```

Bu komut:

- `fcbr0` bridge oluşturur (yoksa)
- bridge IP atar (default `172.16.0.1/24`)
- IP forwarding açar
- `MICROVM_OUT_IFACE` verilirse NAT kuralı ekler

### 4.2 API çalıştırma

```bash
make run
```

### 4.3 VM oluşturma

```bash
curl -sS -X POST http://localhost:8080/vms \
  -H "Content-Type: application/json" \
  -d '{
    "name":"vm-1",
    "vcpu":1,
    "memory_mib":512,
    "kernel_image":"/var/lib/firecracker/vmlinux",
    "rootfs_image":"/var/lib/firecracker/rootfs.ext4"
  }'
```

### 4.4 VM başlatma

```bash
curl -sS -X POST http://localhost:8080/vms/<vm-id>/start
```

### 4.5 Smoke test

API ayaktayken:

```bash
make smoke-test \
  KERNEL_IMAGE=/var/lib/firecracker/vmlinux \
  ROOTFS_IMAGE=/var/lib/firecracker/rootfs.ext4
```

### 4.6 Host network temizliği

```bash
make host-clean MICROVM_OUT_IFACE=eth0
```

## 5) API Sözleşmesi

### Health

- `GET /healthz`
- Response: `{"status":"ok"}`

### VM Listeleme

- `GET /vms`

### VM Detayı

- `GET /vms/{id}`

### VM Oluşturma

- `POST /vms`
- Request body:

```json
{
  "name": "vm-1",
  "vcpu": 1,
  "memory_mib": 512,
  "kernel_image": "/var/lib/firecracker/vmlinux",
  "rootfs_image": "/var/lib/firecracker/rootfs.ext4"
}
```

### VM Başlatma

- `POST /vms/{id}/start`

### VM Durdurma

- `POST /vms/{id}/stop`

### VM Silme

- `DELETE /vms/{id}`
- Not: Çalışan VM doğrudan silinmez, önce stop edilmelidir.

## 6) Firecracker Entegrasyon Akışı

`Create` aşamasında adapter:

1. VM workspace açar (`FIRECRACKER_WORKSPACE/<vm-id>`)
2. Firecracker process başlatır (`--api-sock <socket>`)
3. Socket hazır olana kadar bekler
4. Firecracker API çağrıları yapar:
   - `PUT /machine-config`
   - `PUT /boot-source`
   - `PUT /drives/rootfs`
   - `PUT /network-interfaces/eth0` (tap/mac hazırsa)

`Start` aşamasında:

- `PUT /actions` body: `{"action_type":"InstanceStart"}`

`Stop` aşamasında:

- `PUT /actions` body: `{"action_type":"SendCtrlAltDel"}`

`Delete` aşamasında:

- process terminate + socket/workspace cleanup

## 7) TAP/Bridge Network Detayları

Network manager, VM create sırasında:

1. `ip tuntap add dev <tap> mode tap`
2. `ip link set <tap> master <bridge>`
3. `ip link set dev <tap> up`

VM modelinde saklanan alanlar:

- `tap_device`
- `guest_ip`
- `guest_mac`
- `socket_path`

Notlar:

- IP tahsisi şu anda deterministic ve basit bir algoritma ile yapılır.
- Production'da gerçek IPAM (çakışma kontrolü + lease) eklenmelidir.

## 8) Konfigürasyon

### Uygulama env değişkenleri

- `HTTP_PORT` (default `8080`)
- `FIRECRACKER_BIN` (default `/usr/local/bin/firecracker`)
- `FIRECRACKER_WORKSPACE` (default `/tmp/microvm`)
- `MICROVM_BRIDGE` (default `fcbr0`)
- `MICROVM_SUBNET_PREFIX` (default `172.16.0`)

### Host setup env değişkenleri

- `MICROVM_BRIDGE` (default `fcbr0`)
- `MICROVM_BRIDGE_CIDR` (default `172.16.0.1/24`)
- `MICROVM_OUT_IFACE` (NAT için, ornek `eth0`)

## 9) Makefile Hedefleri

- `make build`: binary build (`./bin/microvm-api`)
- `make run`: API servis çalıştırma
- `make host-setup`: bridge/NAT hazırlığı
- `make host-clean`: bridge/NAT teardown
- `make smoke-test`: health + create/start akış testi
- `make fmt`: Go dosyalarını formatla
- `make test`: testleri çalıştır
- `make clean`: build artifact temizliği

## 10) Operasyon ve Gözlemlenebilirlik

- Loglama `slog` ile JSON formatındadır.
- Runtime ve network adımlarında VM ID bazlı loglar üretilir.
- Sonraki adım önerileri:
  - Prometheus metrikleri (`create latency`, `running VM count`)
  - OpenTelemetry tracing
  - audit log

## 11) Sınırlamalar (Mevcut Sürüm)

- Repository in-memory; restart sonrası state kaybolur
- Scheduling yok (tek host varsayımı)
- AuthN/AuthZ yok
- Snapshot/restore yok
- Retry/backoff politikaları minimal
- Network policy ve tenant izolasyonu temel seviyede

## 12) Production Yol Haritası

1. Persistence: PostgreSQL + migration
2. Async işler: queue/worker (create/start/stop)
3. Güvenlik: JWT, RBAC, tenant quota
4. Runtime hardening: jailer, cgroup, seccomp, namespace
5. Network: gerçek IPAM + policy (nftables)
6. Storage: image registry + snapshot/restore
7. Gözlemlenebilirlik: metrics + traces + audit

## 13) Sorun Giderme

### "tap networking requires linux host"

- Servis Linux dışında çalışıyor. Firecracker/TAP için Linux gerekir.

### "ip tuntap ... failed"

- Root yetkisi veya kernel modülü eksik olabilir.
- `sudo` ile host setup yapıldığını doğrula.

### "timed out waiting for socket"

- Firecracker binary path yanlış olabilir.
- Kernel/rootfs yolu yanlış ya da erişim yok olabilir.
- `FIRECRACKER_BIN` ve dosya izinlerini kontrol et.

### VM create başarılı ama start başarısız

- Firecracker config adımlarından biri invalid olabilir.
- `kernel_image` / `rootfs_image` dosyalarının doğruluğunu kontrol et.

## 14) Geliştirme Notları

- Kod değişikliklerinden sonra:
  - `make fmt`
  - `go build ./...`
  - `make test`
- API denemelerinde hızlı akış:
  - `make run`
  - `make smoke-test`
