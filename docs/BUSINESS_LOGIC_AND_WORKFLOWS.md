# Business Logic & Workflows — ColdChain

1. Register shipments with safe temperature bounds.
2. Record telemetry and accumulate real/interval excursion minutes -> `low`/`medium`/`high` spoilage risk.
3. Transfer custody only when `from_party` matches current custodian.
