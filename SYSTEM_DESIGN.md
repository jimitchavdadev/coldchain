# ColdChain — System Design

- **Backend**: Go `:8106` REST API (`GET /api/v1/health`, `GET/POST /api/v1/shipments`, `GET/POST /api/v1/telemetry`, `GET/POST /api/v1/handovers`) backed by thread-safe `ColdChainStore` + optional `COLDCHAIN_STATE_FILE` persistence.
- **Frontend**: Angular 19 standalone `AppComponent` with `RxJS` `BehaviorSubject` + 15s interval polling and `api.service.ts` (`VITE_API_BASE_URL`).
- **Testing**: `cd backend && go test -v -race ./...`, `cd frontend && npm test`, and `cd frontend && node e2e-verify.mjs`.
