# Defect Register — ColdChain

| ID | Severity | Affected Feature | Description & Root Cause | Fix Applied | Verification | Status |
|---|---|---|---|---|---|---|
| CC-001 | P0 | Angular Boot | Missing `@angular/compiler` in `package.json` & `main.ts` caused `JIT compiler unavailable` crash. | Installed `@angular/compiler`, imported in `main.ts`, added `ChangeDetectorRef` for ES2022 async updates. | `vite build` + live Chromium E2E | Fixed |
| CC-002 | P1 | Frontend Workflows | `app.component.ts` had 0 forms/buttons, no polling, no error alerts, hardcoded `localhost`. | Added `api.service.ts`, 3 forms, telemetry/custody tables, 15s polling, `role="alert"`/`status`, responsive CSS. | `e2e-verify.mjs` | Fixed |
| CC-003 | P1 | Custody Integrity | `RecordHandover` allowed any `FromParty` to hijack `Custodian`. | Enforced case-insensitive `FromParty == sh.Custodian` (`409 Conflict`) and `ToParty != Custodian`. | `handlers_test.go` + `e2e-verify.mjs` | Fixed |
| CC-004 | P1 | Telemetry & Persistence | Missing `TempC` defaulted to `0.0°C`; `ExcursionMins` hardcoded `+5`; unsorted map; volatile RAM only. | Used `*float64` validation, elapsed/duration mins, `sort.Slice`, optional atomic JSON file persistence. | `handlers_test.go` + reload E2E | Fixed |
| CC-005 | P2 | Security & Server | Wildcard CORS `*`, no `MaxBytesReader`, no HTTP timeouts/graceful shutdown, unbounded slices. | Added `CORS_ORIGINS` allowlist, 1MB body limit, `http.Server` timeouts + `SIGINT`/`SIGTERM` shutdown, capped history. | `go test -race` + inspection | Fixed |
| CC-006 | P2 | Repo Hygiene & Docs | Tracked 10.1 MB `backend/server` binary & `tsconfig.tsbuildinfo`; fabricated `docs/*.md`. | Removed tracked binaries via `git rm`; rewrote docs accurately. | `git status` + inspection | Fixed |
