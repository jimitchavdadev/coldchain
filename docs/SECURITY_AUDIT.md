# Security Audit — ColdChain

## Verified Controls
- **Body & Slice Bounds**: `http.MaxBytesReader` (1 MiB) on all JSON POST endpoints; history slices capped at `5000` entries.
- **Input & Domain Validation**: Strict `*float64` presence checks, temperature `[-80, 80]` and humidity `[0, 100]` bounds, `400` on malformed JSON, `422` on invalid fields, `409` on duplicate IDs or custodian mismatch.
- **CORS & HTTP Timeouts**: Replaced wildcard `*` with `CORS_ORIGINS` allowlist; configured `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, and graceful shutdown.

## Unresolved Risks
- **No Authentication / RBAC**: All endpoints remain unauthenticated; custody handovers verify `from_party` string match rather than cryptographic/session identity.
