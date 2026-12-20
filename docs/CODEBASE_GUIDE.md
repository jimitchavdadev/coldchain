# Codebase Guide — ColdChain: Perishable Goods Monitoring (A05)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Directory & File Inventory
Total tracked source/config files (excluding `node_modules`, `.next`, `.git`, build caches): **22**

```text
.gitignore
PROJECT_STATUS.md
README.md
ROADMAP.md
SYSTEM_DESIGN.md
backend/go.mod
backend/server
backend/cmd/server/main.go
backend/internal/api/handlers.go
backend/internal/api/handlers_test.go
backend/internal/domain/models.go
backend/internal/store/memory.go
frontend/index.html
frontend/package-lock.json
frontend/package.json
frontend/tsconfig.json
frontend/tsconfig.tsbuildinfo
frontend/src/main.ts
frontend/src/app/app.component.ts
frontend/src/app/models.ts
frontend/src/test/models.spec.ts
scripts/check_line_limit.sh
```

## 2. Entry Points & Key Files
- **Frontend entry/pages:**
- `frontend/src/app/app.component.ts`
- **Test suites:**
- `backend/internal/api/handlers_test.go`
- `frontend/src/test/models.spec.ts`

## 3. Dependency Management
- **Backend packages:** None listed
- **Frontend packages:** @angular/common, @angular/core, @angular/platform-browser, rxjs, typescript, vite, vitest, zone.js
