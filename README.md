# ColdChain — Perishable Goods Telemetry & Custody Tracking

ColdChain is a full-stack cold-chain monitoring platform built with **Go (`net/http`)** and **Angular 19 + RxJS**. It tracks temperature-controlled shipments, calculates excursion duration and spoilage risk (`low` / `medium` / `high`), enforces custody-chain handovers, and persists state atomically via an optional JSON state file (`COLDCHAIN_STATE_FILE`).

## Table of Contents

- [Problem Statement](#problem-statement)
- [Key Capabilities](#key-capabilities)
- [Application Screenshots](#application-screenshots)
- [Technology Stack](#technology-stack)
- [System Architecture](#system-architecture)
- [Workflows, Data Model & API](#workflows-data-model--api)
- [Security & Reliability Controls](#security--reliability-controls)
- [Project Structure](#project-structure)
- [Local Setup, Running & Testing](#local-setup-running--testing)
- [Verified Test Results](#verified-test-results)
- [Known Limitations & Roadmap](#known-limitations--roadmap)
- [Documentation Index](#documentation-index)
- [Contributing](#contributing)

## Problem Statement

Perishable agricultural shipments (berries, seafood, dairy) lose value rapidly during temperature excursions or unverified handoffs. ColdChain provides real-time excursion tracking and an append-only custody ledger that rejects unauthorized custodian transfers.

## Key Capabilities

- **Shipment Registration:** Create shipments with safe `min_temp_c` / `max_temp_c` bounds and duplicate-ID conflict protection (`409 Conflict`).
- **Telemetry & Excursion Accounting:** Records temperature/humidity readings, accumulates real or interval `excursion_mins`, updates status (`in_transit` / `excursion_alert`), and classifies `spoilage_risk`.
- **Custody Handover Enforcement:** Verifies `from_party` matches the shipment's current `custodian` before transferring custody and recording evidence notes.
- **Angular 19 + RxJS Dashboard:** Live 15-second polling, interactive shipment cards, 3 operational forms, telemetry/custody logs, and inline `role="alert"` / `role="status"` feedback.

## Application Screenshots

Captured from the live Go API + Angular 19 frontend during Chromium E2E verification (`frontend/e2e-verify.mjs`):

| Desktop Dashboard & Custody Ledger | Mobile Responsive Layout (`375x812`) |
|---|---|
| ![ColdChain Desktop Dashboard](./docs/assets/screenshots/dashboard.png) | ![ColdChain Mobile Dashboard](./docs/assets/screenshots/mobile-dashboard.png) |

| Screenshot | What It Demonstrates | Verification Scenario |
|---|---|---|
| [`dashboard.png`](./docs/assets/screenshots/dashboard.png) | Created `SHP-103`, logged `8.5°C` excursion (`high` risk), transferred custody to `Portland Cold Terminal`, persisted across reload | `frontend/e2e-verify.mjs` |
| [`mobile-dashboard.png`](./docs/assets/screenshots/mobile-dashboard.png) | Mobile responsive layout with zero horizontal overflow and `409` custody-conflict alert | `frontend/e2e-verify.mjs` |

## Technology Stack

- **Backend:** Go 1.24 (`net/http` stdlib), `sync.RWMutex` store + atomic JSON persistence
- **Frontend:** Angular 19 (`@angular/core`, `@angular/common`, `@angular/platform-browser`, `@angular/compiler`), RxJS 7.8, Zone.js 0.15, TypeScript 5.7, Vite 6
- **Testing:** `go test -v -race ./...`, Vitest 3.2, Playwright Chromium E2E

## System Architecture

```mermaid
flowchart LR
  UI["Angular 19 + RxJS SPA (frontend/src/app/)"] -->|REST JSON| API["Go net/http Server (backend/internal/api/)"]
  API --> Store["ColdChainStore (backend/internal/store/memory.go)"]
  Store -->|Optional Atomic Write| File["JSON State File (COLDCHAIN_STATE_FILE)"]
```

## Workflows, Data Model & API

- **Domain Models (`backend/internal/domain/models.go`):** `Shipment`, `TelemetryPoint`, `CustodyHandover`.
- **Endpoints:**
  - `GET /api/v1/health` — Service health status.
  - `GET /api/v1/shipments` & `POST /api/v1/shipments` — Sorted shipment list and validated registration (`201` / `409` / `422`).
  - `GET /api/v1/telemetry` & `POST /api/v1/telemetry` — Telemetry history and excursion evaluation (`temp_c` in `[-80, 80]`, `humidity_pct` in `[0, 100]`).
  - `GET /api/v1/handovers` & `POST /api/v1/handovers` — Custody ledger and custodian-verified handover (`409` on `from_party` mismatch).

## Security & Reliability Controls

- `http.MaxBytesReader` (1 MiB) on all JSON POST bodies; history slices capped at `5000` entries.
- `http.Server` timeouts (`ReadTimeout: 10s`, `WriteTimeout: 15s`, `IdleTimeout: 60s`) and graceful `SIGINT`/`SIGTERM` shutdown.
- `CORS_ORIGINS` allowlist (default `http://localhost:5105,http://127.0.0.1:5105`).
- Atomic temp-file-and-rename persistence (`persistence.go`).

## Project Structure

```text
coldchain/
├── backend/
│   ├── cmd/server/main.go
│   ├── internal/api/         # handlers.go & handlers_test.go
│   ├── internal/domain/      # models.go
│   └── internal/store/       # memory.go & persistence.go
├── frontend/
│   ├── src/app/              # app.component.ts, app.component.html, api.service.ts, models.ts
│   ├── src/test/models.spec.ts
│   └── e2e-verify.mjs
├── docs/                     # Audit reports & screenshots
└── scripts/check_line_limit.sh
```

## Local Setup, Running & Testing

### Environment Variables
- `API_PORT` — Go HTTP port (default `8106`)
- `COLDCHAIN_STATE_FILE` — Optional path for JSON state persistence
- `CORS_ORIGINS` — Comma-separated allowed origins
- `VITE_API_BASE_URL` — Frontend API base URL (default `http://127.0.0.1:8106/api/v1`)

### Run & Test

```bash
# Backend tests & server
cd backend && go test -v -race ./...
COLDCHAIN_STATE_FILE=/tmp/coldchain.json go run ./cmd/server

# Frontend build, unit test & preview
cd frontend && npm ci && npm test && npm run build && npm run dev
```

## Verified Test Results

- `go test -v -race ./...`: **Passed** (`TestColdChainEndpointsPersistenceAndValidation`)
- `cd frontend && npm test`: **1/1 passed** (`src/test/models.spec.ts`)
- `cd frontend && tsc --noEmit && npm run build`: **Passed**
- `node frontend/e2e-verify.mjs`: **Passed** (create shipment, excursion telemetry, custody handover, reload persistence, `409` conflict alert, mobile/tablet overflow check, 0 console/page errors)
- `bash scripts/check_line_limit.sh`: **Passed** (`<= 200` lines/file)

## Known Limitations & Roadmap

- **Limitations:** No authentication/RBAC on API routes; uses JSON file persistence instead of TimescaleDB/PostgreSQL; no Prometheus/Grafana or Docker Compose manifests exist; Angular runtime `@angular/compiler` increases bundle size (`987 kB` JS).
- **Roadmap:** Add AOT Angular CLI build, JWT authentication for carriers/inspectors, and TimescaleDB persistence.

## Documentation Index

- [Audit Report](./docs/AUDIT_REPORT.md)
- [Feature Verification Matrix](./docs/FEATURE_VERIFICATION_MATRIX.md)
- [Defect Register](./docs/DEFECT_REGISTER.md)
- [E2E Test Report](./docs/E2E_TEST_REPORT.md)
- [Security Audit](./docs/SECURITY_AUDIT.md)
- [Final Quality Report](./docs/FINAL_QUALITY_REPORT.md)

## Contributing

Branch from `dev`, ensure `bash scripts/check_line_limit.sh`, `go test -v -race ./...`, `npm test`, and `npm run build` pass.

## License

Copyright 2026 Jimit Chavda. Licensed under the [Apache License, Version 2.0](LICENSE).
