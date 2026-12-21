# System Architecture — ColdChain

Angular 19 + RxJS SPA communicates with Go `net/http` API (`:8106`) backed by `ColdChainStore` with optional atomic JSON file persistence (`COLDCHAIN_STATE_FILE`). TimescaleDB, Prometheus/Grafana, and Docker Compose do not exist.
