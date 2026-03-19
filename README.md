# lab-datadog-dashboard

[![project](https://img.shields.io/badge/github-psaraiva%2Flab--datadog--dashboard-blue)](https://github.com/psaraiva/lab-datadog-dashboard)
[![License: CC BY-NC-ND 4.0](https://img.shields.io/badge/License-CC_BY--NC--ND_4.0-lightgrey.svg)](https://creativecommons.org/licenses/by-nc-nd/4.0/)

[![Go Report Card](https://goreportcard.com/badge/github.com/psaraiva/lab-datadog-dashboard?style=flat)](https://goreportcard.com/report/github.com/psaraiva/lab-datadog-dashboard)
[![codecov](https://codecov.io/gh/psaraiva/lab-datadog-dashboard/branch/main/graph/badge.svg)](https://codecov.io/gh/psaraiva/lab-datadog-dashboard)

[![Language: Português](https://img.shields.io/badge/Language-Portugu%C3%AAs-green?style=flat-square)](./README.pt-BR.md)

A Go lab application for exploring **Datadog observability** — distributed tracing (APM), StatsD metrics, and structured logging — using a simulated backend service with controllable failure injection.

## Overview

The application exposes a small HTTP API built with [Fiber](https://gofiber.io/). On each request it simulates a call to an external service, emitting traces and metrics to a Datadog Agent. A sabotage mechanism lets you force specific HTTP status codes to test alerting and dashboards.

```
Client → GET /api/external
              │
              ├─ DelayMiddleware (50–900 ms random delay)
              ├─ MetricsMiddleware (records count + latency)
              └─ CallExternal handler
                    └─ sabotage.State → resolves status code
                          ├─ 200  → 20–1499 ms delay
                          ├─ 400  → 1000–2999 ms delay
                          └─ 500  → 3000–6999 ms delay
```

## Features

- **APM Tracing** — parent/child spans with service, environment and version tags
- **StatsD Metrics** — request count and latency histograms via `golab.*` namespace
- **Structured Logging** — JSON logs with `dd.trace_id` and `dd.span_id` for log-trace correlation
- **Sabotage Mode** — force `200 / 400 / 500` responses to simulate failures
- **Docker Compose** — app + Datadog Agent wired together out of the box

## Requirements

- Go 1.25+
- Docker & Docker Compose
- `jq` (optional, for formatted endpoint output)
- A Datadog account with a valid API key

## Getting Started

### Run locally (no Docker)

```bash
make deps   # go mod tidy
make run    # go run ./cmd/
```

### Run with Docker Compose

```bash
make up     # docker-compose up --build -d
make logs   # stream app logs
make down   # stop and remove containers
```

## Configuration

Configuration is loaded from `config.yaml` and can be overridden with environment variables.

| YAML key        | Environment variable | Default                  | Description                        |
|-----------------|----------------------|--------------------------|------------------------------------|
| `server.port`   | `SERVER_PORT`        | `3000`                   | HTTP listen port                   |
| `dd.agent.addr` | `DD_AGENT_ADDR`      | `localhost:8125`         | Datadog StatsD agent (UDP)         |
| `dd.apm.addr`   | `DD_APM_ADDR`        | `localhost:8126`         | Datadog APM agent (TCP)            |
| `app.env`       | `APP_ENV`            | `development`            | Environment tag for traces/metrics |
| `dd.api.key`    | `DD_API_KEY`         | `YOUR_DATADOG_API_KEY`   | **Datadog API key** _(required)_   |

> **Important:** `DD_API_KEY` must be set before running the application. Replace `YOUR_DATADOG_API_KEY` with your real key in the relevant file for your run mode:
>
> - **Local (`config.yaml`):** edit the `dd.api.key` field directly.
> - **Docker Compose (`docker-compose.yml`):** edit the `DD_API_KEY` value under the `datadog-agent` service.
>
> The Datadog Agent uses this key to authenticate and forward metrics, traces, and logs to your account.

Docker Compose sets `DD_AGENT_ADDR=datadog-agent:8125` and `DD_APM_ADDR=datadog-agent:8126` automatically.

## Endpoints

| Method | Path             | Description                                      |
|--------|------------------|--------------------------------------------------|
| GET    | `/health`        | Health check                                     |
| GET    | `/api/external`  | Simulated external API call                      |
| POST   | `/sabotage?code` | Force a status code (`0`=reset, `200`,`400`,`500`)|

### Example responses

```bash
# Health check
curl http://localhost:3000/health

# External API call
curl http://localhost:3000/api/external

# Force 500 errors
curl -X POST "http://localhost:3000/sabotage?code=500"

# Reset to random behavior
curl -X POST "http://localhost:3000/sabotage?code=0"
```

Default random distribution: **70% 200**, **20% 400**, **10% 500**.

## Datadog Dashboard Template

The file [`dashboard/datadog_dashboard.json`](dashboard/datadog_dashboard.json) contains a ready-to-import dashboard template titled **"Go Lab — API Metrics"** with panels for HTTP request counts by status code and external API call metrics.

**How to import into the Datadog UI:**

1. Log in to [app.datadoghq.com](https://app.datadoghq.com)
2. Go to **Dashboards → New Dashboard**
3. Click the **gear icon (⚙)** in the top-right corner and select **Import dashboard JSON**
4. Paste or upload the contents of `dashboard/datadog_dashboard.json`
5. Click **Yes, Replace** to confirm

> **Note:** make sure the application is running and sending metrics before opening the dashboard, otherwise the panels will show no data. Run `make load` to generate a first batch of metrics.

---

## REST Client (VS Code)

The file [`.cli_rest/app.http`](.cli_rest/app.http) contains ready-to-use requests for the [REST Client](https://marketplace.visualstudio.com/items?itemName=humao.rest-client) extension (`humao.rest-client`).

**Install the extension:**

```
ext install humao.rest-client
```

**Usage:** open `.cli_rest/app.http` in VS Code and click **Send Request** above any request block.

The file includes:

| Request | Description |
|---------|-------------|
| `GET /health` | Health check |
| `GET /api/external` | External API call (random behavior) |
| `POST /sabotage?code=500` | Force 500 errors |
| `POST /sabotage?code=400` | Force 400 errors |
| `POST /sabotage?code=200` | Force 200 responses |
| `POST /sabotage?code=0` | Reset to random behavior |

The base URL is defined as a variable at the top of the file:

```http
@baseUrl = http://localhost:3000
```

Change it once to point at any environment without editing individual requests.

---

## Debugging with VS Code + Delve

The file [`.vscode/launch.json`](.vscode/launch.json) configures the Go debugger (`dlv`) for VS Code.

**Requirements:** install the [Go extension](https://marketplace.visualstudio.com/items?itemName=golang.go) for VS Code, which bundles `dlv` automatically.

**Start a debug session:**

1. Press `F5` or go to **Run → Start Debugging**
2. Select the configuration **"Debug lab-datadog-dashboard"**

The debugger will compile and launch `cmd/main.go` with the following environment:

| Variable | Value |
|----------|-------|
| `APP_ENV` | `development` |
| `PORT` | `3000` |
| `DATADOG_ADDR` | `localhost:8125` |
| `APM_ADDR` | `localhost:8126` |

You can set **breakpoints** in any `.go` file, inspect variables, step through code, and evaluate expressions in the Debug Console — all while the server handles live HTTP requests.

> **Note:** make sure the Datadog Agent is reachable at the configured addresses, or start it first with `make up`.

---

## Makefile Targets

```
Local development
  make deps              Download and tidy Go dependencies
  make build             Compile binary to bin/server
  make run               Run server locally
  make test              Run unit tests with race detector
  make coverage          Generate HTML coverage report (coverage.html)

Docker Compose
  make up                Build and start all services (detached)
  make down              Stop and remove containers
  make logs              Stream live app logs

Endpoints
  make health            GET /health
  make external          GET /api/external
  make sabotage CODE=500 Force a status code on the external API
  make reset-sabotage    Reset sabotage to random behavior
  make load              Send 50 requests to generate metrics data

Utilities
  make help              List all targets with descriptions
```

`BASE_URL` defaults to `http://localhost:3000` and can be overridden:

```bash
make external BASE_URL=http://staging.example.com
```

## Project Structure

```
.
├── cmd/
│   └── main.go                  # Entry point: tracer, metrics, Fiber setup
├── internal/
│   ├── config/
│   │   └── config.go            # Viper-based config loader
│   ├── handlers/
│   │   ├── health.go            # GET /health
│   │   └── external.go          # GET /api/external, POST /sabotage
│   ├── metrics/
│   │   ├── client.go            # StatsD client wrapper
│   │   └── recorder.go          # Metrics interface
│   ├── middleware/
│   │   ├── delay.go             # Random request delay (50–900 ms)
│   │   └── metrics.go           # Request count + latency recording
│   └── sabotage/
│       └── state.go             # Thread-safe forced status code state
├── config.yaml                  # Default configuration
├── docker-compose.yml           # App + Datadog Agent services
├── Dockerfile                   # Multi-stage Go build
└── Makefile                     # Developer workflow targets
```

## Observability Details

### Traces

The Datadog APM tracer creates a trace tree for every request:

```
HTTP GET /api/external          ← root span (Fiber middleware)
  └─ external.api.call          ← child span (CallExternal handler)
       └─ sabotage.call         ← grandchild span (simulated external service)
```

Span tags include: `http.status_code`, `external.status`, `sabotaged`, `external.latency_ms`.

### Metrics

All metrics are emitted under the `golab.` namespace with tags `env`, `status_code`, `method`, `path`, and `service`.

| Metric                            | Type      | Description                        |
|-----------------------------------|-----------|------------------------------------|
| `golab.http.request.count`        | Counter   | Total HTTP requests                |
| `golab.http.request.latency`      | Histogram | Request duration (ms)              |
| `golab.external.api.request.count`| Counter   | External API calls                 |

### Logs

Each request emits a structured JSON log entry correlated with its trace:

```json
{
  "app": "lab-datadog-dashboard",
  "method": "GET",
  "path": "/api/external",
  "status": 200,
  "duration_ms": 342,
  "dd.trace_id": "7234981234",
  "dd.span_id": "1234567890"
}
```

## Running Tests

```bash
make test       # unit tests with race detector
make coverage   # HTML coverage report → coverage.html
```

## License

Copyright (c) 2026 lab-datadog-dashboard contributors.

This project is licensed under **Creative Commons Attribution-NonCommercial-NoDerivatives 4.0 International (CC BY-NC-ND 4.0)**.

You are free to **share** and use this material — including live demonstrations, presentations, workshops, and personal study — provided that:

- **Attribution** is given to the original author(s) with a link to this repository.
- The use is **non-commercial**.
- You do **not distribute modified versions** of this material.

See the [`LICENSE`](LICENSE) file for full terms or visit
[creativecommons.org/licenses/by-nc-nd/4.0](https://creativecommons.org/licenses/by-nc-nd/4.0/).
