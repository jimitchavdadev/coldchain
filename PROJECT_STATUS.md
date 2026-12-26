# ColdChain — Project Status

- **Branch**: `audit/remediation`
- **Backend (`backend/`)**: Go 1.24 HTTP server (`cmd/server/main.go`, `internal/api/handlers.go`, `internal/store/`) with `http.Server` timeouts, graceful shutdown, `MaxBytesReader`, custody-chain validation, real timestamp/interval excursion duration tracking, deterministic shipment sorting, and optional atomic JSON persistence (`COLDCHAIN_STATE_FILE`).
- **Frontend (`frontend/`)**: Angular 19 + RxJS (`@angular/compiler` included for runtime compilation) with shipment cards, telemetry & handover & registration forms, telemetry/custody logs, 15s polling, `ChangeDetectorRef` sync, error alerts, and responsive layout.
- **Verified**: `go test -v -race ./...`, `tsc --noEmit && vite build`, `vitest run`, live Playwright E2E (`e2e-verify.mjs`), and `scripts/check_line_limit.sh`.
