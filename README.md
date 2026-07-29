# Huawei B525 Prometheus Exporter

Prometheus exporter for Huawei B525s-23a routers.

It polls:
- `/api/device/signal`
- `/api/monitoring/traffic-statistics`

and exposes parsed metrics at `/metrics` on port `9101` by default.

## Metrics

Main metric families:
- `huawei_b525_signal_value{metric="..."}`
- `huawei_b525_traffic_value{metric="..."}`
- `huawei_b525_router_info{cell_id="...",transmode="...",enodeb_id="...",band="...",plmn="..."} 1`
- `huawei_b525_exporter_scrape_error` (0 or 1)

## Configuration

Environment variables:
- `ROUTER_URL` (default: `http://192.168.0.1`)
- `LISTEN_ADDR` (default: `:9101`)
- `SCRAPE_TIMEOUT` (default: `5s`)

## Run Locally

```bash
go run .
```

Then test:

```bash
curl http://localhost:9101/metrics
curl http://localhost:9101/healthz
```

## Run With Docker

Build and run:

```bash
docker build -t huawei-b525-exporter .
docker run --rm -p 9101:9101 \
  -e ROUTER_URL=http://192.168.0.1 \
  huawei-b525-exporter
```

For Raspberry Pi aarch64 (64-bit OS), force an arm64 build:

```bash
docker build --platform linux/arm64 -t huawei-b525-exporter .
docker run --rm -p 9101:9101 \
  -e ROUTER_URL=http://192.168.0.1 \
  huawei-b525-exporter
```

Or with compose:

```bash
docker compose up -d --build
```

The included compose file sets `platform: linux/arm64` for Raspberry Pi aarch64.

If you see `exec /huawei-b525-exporter: exec format error`, the image architecture does not match the host architecture. Rebuild on the Pi with `--platform linux/arm64`.

## Prometheus Scrape Config

```yaml
scrape_configs:
  - job_name: huawei_b525
    metrics_path: /metrics
    static_configs:
      - targets:
          - exporter-host-or-ip:9101
```

If Prometheus runs in Docker and cannot reach your host exporter, use the host LAN IP or `host.docker.internal` where available.
