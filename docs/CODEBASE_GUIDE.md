# Codebase Guide — ColdChain

- `backend/cmd/server/main.go`: HTTP server & graceful shutdown
- `backend/internal/domain/models.go`: Domain structs
- `backend/internal/store/`: `memory.go` + `persistence.go`
- `backend/internal/api/`: `handlers.go` + `handlers_test.go`
- `frontend/src/app/`: Angular component, template, API service, models
