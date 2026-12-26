# Technical Decisions — ColdChain

- Added `@angular/compiler` in `main.ts` so Vite bundles a working Angular 19 runtime.
- Added `COLDCHAIN_STATE_FILE` atomic JSON persistence without introducing external DB dependencies.
