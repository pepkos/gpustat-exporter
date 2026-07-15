# AGENTS.md — gpustat-exporter

## What this repo does

**Prometheus exporter** for NVIDIA GPU statistics. Scrapes `gpustat` CLI output at a configurable interval and exposes metrics on an HTTP endpoint (`/metrics`). Optional integration with `gputemps` for core/junction/VRAM temperature metrics.

**Module**: `github.com/Qehbr/gpustat-exporter`
**License**: GPLv3

## Architecture

- **Language**: Go 1.21
- **Single file**: `main.go` (587 lines)
- **Dependency**: `github.com/prometheus/client_golang v1.18.0` (6 indirect deps)
- Exposes HTTP server on configurable port (default `:9101`)
- No graceful shutdown — `http.ListenAndServe` blocks forever; no signal/context handling

### Metrics flow

```
gpustat (CLI) ──parse──▶ main.go ──scrape──▶ Prometheus ──query──▶ Grafana
gputemps (JSON) ──JSON──▶ main.go ──independently collected─────▶┘
```

**gputemps** runs independently (only when `--gputemps.enabled=true`); failures are non-fatal (logged as warnings).

### Metrics exposed

| Metric                              | Labels                        | Type   |
|-------------------------------------|-------------------------------|--------|
| `gpustat_temperature_celsius`       | hostname, gpu_index, gpu_name | Gauge  |
| `gpustat_utilization_percent`       | hostname, gpu_index, gpu_name | Gauge  |
| `gpustat_memory_used_megabytes`     | hostname, gpu_index, gpu_name | Gauge  |
| `gpustat_memory_total_megabytes`     | hostname, gpu_index, gpu_name | Gauge  |
| `gpustat_memory_utilization_percent`| hostname, gpu_index, gpu_name | Gauge  |
| `gpustat_process_count`             | hostname, gpu_index, gpu_name | Gauge  |
| `gpustat_user_memory_megabytes`     | hostname, gpu_index, gpu_name, username | Gauge |
| `gpustat_process_memory_megabytes`  | hostname, gpu_index, gpu_name, username, process_memory | Gauge |
| `gpustat_core_temperature_celsius`  | hostname, gpu_index           | Gauge  |
| `gpustat_junction_temperature_celsius` | hostname, gpu_index        | Gauge  |
| `gpustat_vram_temperature_celsius`  | hostname, gpu_index           | Gauge  |
| `nvidia_driver_info`                | hostname, version             | Gauge  |
| `gpustat_scrape_success`            |                               | Gauge  |
| `gpustat_scrape_duration_seconds`   |                               | Gauge  |

**Computed metrics**: `gpustat_memory_utilization_percent` = (used/total)*100
**Stale label cleanup**: `gpuUserMemory` and `gpuProcessMemory` use `DeleteLabelValues` for removed entries; `previousUserMemoryLabels` / `previousProcessMemoryLabels` track stale labels. Basic metrics use `Reset()`.

### Parsing logic (`parseGPUStatOutput`, `main.go:221`)

- `gpustat` text parsed line-by-line with `bufio.Scanner`
- **Line 1** (hostname+driver): first field = hostname, last field = driver version (requires ≥5 fields)
- **GPU lines**: must start with `[`; parsed by `parseGPULine`
  - GPU index: regex `^\[(\d+)\]`
  - Split by `|`, minimum 3 parts
  - Part 0: GPU name (index prefix stripped)
  - Part 1: Temperature + utilization — `(\d+)[°']C,\s*(\d+)\s*%` (accepts `°` and `'` as degree symbol)
  - Part 2: Memory — `(\d+)\s*/\s*(\d+)\s*MB`
  - Part 3 (optional): Processes — `(\w+)\((\d+)M\)` (word chars only for usernames — dots, hyphens won't match)
- Individual GPU parse failures are non-fatal (warnings logged)
- No concurrency controls — `collectMetrics` runs on ticker; slow scrapes may overlap

### gputemps JSON parsing (`collectGPUTempsMetrics`, `main.go:350`)

- Invokes `gputemps --json --once`
- Expects `GPUTempsOutput` struct: `timestamp` (int64), `gpus[]` with `index` (int), `core`, `junction`, `vram` (float64)
- Resets all three gauge vectors before setting values

### HTTP endpoints

| Path         | Description        |
|-------------|-------------------|
| `/`          | HTML status page   |
| `/metrics`   | Prometheus metrics |
| `/version`   | Version string     |
| `/health`    | Health check (200 OK) |

### Flags

| Flag                  | Default      | Description                    |
|-----------------------|-------------|--------------------------------|
| `--web.listen-address`| `:9101`     | HTTP listen address           |
| `--web.telemetry-path`| `/metrics`  | Metrics path                   |
| `--gpustat.path`      | `gpustat`    | Path to gpustat binary        |
| `--gputemps.enabled`  | `false`      | Enable gputemps integration   |
| `--gputemps.path`     | `gputemps`   | Path to gputemps binary       |
| `--scrape.interval`   | `30s`        | Interval between scrapes      |

## Build & run

```bash
# From source
make build       # go build -ldflags="-X 'main.version=dev'" -o gpustat-exporter .
make build VERSION=1.2.3  # sets custom version
make clean       # rm -f gpustat-exporter && go clean

# Run
./gpustat-exporter
./gpustat-exporter --web.listen-address=:9101 --gputemps.enabled

# Lint
golangci-lint run

# From Docker
docker build -t gpustat-exporter .
docker run -d --gpus all -p 9101:9101 gpustat-exporter
```

### Build version injection

- `make build` uses `-ldflags="-X 'main.version=...'"` to inject version at compile time
- Default version is `dev`; override via `VERSION` make variable
- Docker build does NOT inject ldflags — container version always reports `dev`

### Docker build details

- **Stage 1**: `golang:1.21-alpine`, `CGO_ENABLED=0` (statically linked binary)
- **Stage 2**: `python:3.11-slim`, `pip install gpustat`, non-root user `exporter` (UID 1000)
- CMD defaults: `--web.listen-address=:9101 --web.telemetry-path=/metrics`
- `gputemps` binary is NOT included — must be provided externally if `--gputemps.enabled=true`

## CI/CD (GitHub Actions)

### CI (`.github/workflows/ci.yml`)

- **Trigger**: push/PR to `main`
- **lint** job: `ubuntu-latest`, Go 1.21, `golangci/golangci-lint-action@v6`
- **build** job: `ubuntu-latest`, Go 1.21, `go mod download`, `make build`, binary validation

### Release (`.github/workflows/release.yml`)

- **Trigger**: push of tags matching `v*`
- **Builds**: `GOOS=linux GOARCH=amd64` → `gpustat-exporter-linux-amd64`, `GOOS=linux GOARCH=arm64` → `gpustat-exporter-linux-arm64`
- **Creates**: `checksums.txt` via `sha256sum`
- **Release notes**: auto-generated from `git log` diff between current and previous tag
- **Assets**: two binaries + checksums.txt uploaded via `softprops/action-gh-release@v2`

### Linting (`.golangci.yml`)

- Linters: `gofmt` (simplify: true), `goimports`, `govet`, `staticcheck`, `errcheck`, `ineffassign`, `unused`, `gosimple`, `misspell`
- `goimports.local-prefixes: github.com/Qehbr/gpustat-exporter`
- `run.timeout: 5m`, `run.tests: true`
- `issues.exclude-use-default: false`, no max issues limits

## Tests

No automated tests present.

## Systemd deployment (`gpustat-exporter.service`)

- User: `nobody` / Group: `nogroup`
- `Restart=on-failure`, `RestartSec=5s`
- `After=network.target`, `WantedBy=multi-user.target`
- ExecStart: `--web.listen-address=:9101 --web.telemetry-path=/metrics`

## Scripts

### `scripts/build-gputemps-docker.sh`

Extracts a binary from a Docker container image built from a provided Dockerfile.

- **Env vars**: `SOURCE_DIR`, `DOCKERFILE_PATH`, `IMAGE_NAME`, `BINARY_IN_IMAGE`
- **Argument**: output path (default: `$(pwd)/bin/gputemps`)
- Auto-detects binary at `/gputemps`, `/usr/local/bin/gputemps`, or `/usr/local/bin/gpustat-exporter`
- Cleanup via `trap cleanup EXIT`

## Grafana dashboard (`grafana-dashboard.json`)

**8 panels**, refresh 30s, uid `gpustat-dashboard`, dark style:

1. **GPU Utilization Overview** — bargauge (gradient, horizontal), thresholds: green→yellow(50)→red(80)
2. **GPU Memory Utilization Overview** — bargauge, same thresholds
3. **GPU Status Table** (h:12) — merged 4 queries; "Status" column (Available/In Use); thresholds on Util (30/80), Memory (50/80), Temperature (70/85)
4. **GPU Usage by User** (h:10) — thresholds: green→yellow(5000)→red(15000)
5. **GPU Utilization Over Time** — timeseries (12w)
6. **GPU Memory Utilization Over Time** — timeseries (12w)
7. **GPU Temperature** — timeseries (unit: celsius)
8. **Number of Processes per GPU** — timeseries (unit: short)

Template variable: `$hostname` queries `label_values(gpustat_utilization_percent, hostname)` for multi-host filtering.

Import: Dashboards → Import → upload `grafana-dashboard.json` → select Prometheus datasource.

## Known Issues & Observations

1. **No graceful shutdown**: `http.ListenAndServe` blocks with no signal handling
2. **No concurrency safety**: `collectMetrics` on ticker — overlapping scrapes possible
3. **Process username regex limitation**: `(\w+)\((\d+)M\)` only matches word characters — usernames with dots or hyphens won't parse
4. **gputemps missing from Docker**: Dockerfile only installs `gpustat`; `--gputemps.enabled=true` will fail at runtime
5. **Memory management**: Basic metrics use `Reset()`, but `gpuUserMemory`/`gpuProcessMemory` use `DeleteLabelValues` — different cleanup pattern

## Key files

- `main.go` — entire application (metrics, parsing, HTTP server)
- `Dockerfile` — multi-stage build (Go → python:3.11-slim with gpustat)
- `Makefile` — build targets with version injection
- `go.mod` — module definition (`github.com/Qehbr/gpustat-exporter`, Go 1.21)
- `gpustat-exporter.service` — systemd unit file
- `grafana-dashboard.json` — pre-built Grafana dashboard (8 panels)
- `scripts/build-gputemps-docker.sh` — extract binary from a Docker image
- `.golangci.yml` — linting configuration
- `README.md` — end-user documentation with installation, usage, metrics list
