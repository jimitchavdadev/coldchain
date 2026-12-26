# Feature Verification Matrix — ColdChain

| Feature | Requirement | UI | Backend | Database | Tests | Verification | Result | Evidence | Remediation |
|---|---|---|---|---|---|---|---|---|---|
| Health check | Return service status | N/A | `GET /api/v1/health` | N/A | `handlers_test.go` | `go test -race` + `curl` | Pass | 200 OK | Unchanged |
| Shipment listing & registration | List sorted shipments and register new shipments with bounds | `app.component.html` cards & form | `GET/POST /api/v1/shipments` | `ColdChainStore` + JSON file | `handlers_test.go`, `e2e-verify.mjs` | `go test` + Playwright E2E | Pass | Created `SHP-103`, 409 on duplicate, persists reload | Added `CreateShipment`, deterministic sort, UI form |
| Telemetry & excursion tracking | Record temp/humidity, compute real/interval excursion mins & spoilage risk | `Record Telemetry` form & log table | `GET/POST /api/v1/telemetry` | `ColdChainStore` + JSON file | `handlers_test.go`, `e2e-verify.mjs` | `go test` + Playwright E2E | Pass | `8.5°C` / `25m` -> `excursion_alert` / `high` | Pointer `TempC`, bounds check, elapsed mins, UI log |
| Custody handovers | Enforce `from_party == current custodian` and record ledger | `Custody Handover` form & ledger | `GET/POST /api/v1/handovers` | `ColdChainStore` + JSON file | `handlers_test.go`, `e2e-verify.mjs` | `go test` + Playwright E2E | Pass | `409` on wrong party; `201` transfers custodian | Added custodian guard, `409` error, UI form & ledger |
| TimescaleDB / Grafana / Docker | Claimed in old docs | N/A | Missing | Missing | None | Static inspection | Not implemented | 0 SQL/Grafana/Docker files | Updated docs truthfully |
