# CI/CD Workflow

**Project:** Personal AI Assistant
**Source of Truth:** SRS 34

## Pipeline (SRS 34)
```text
Pull Request
   ↓
Lint
   ↓
Unit Test
   ↓
Build
   ↓
UI Test (XCUITest)
   ↓
E2E (P0 gate)
   ↓
Deploy (backend) / TestFlight (iOS)
```

## GitHub Actions
Workflow files di `.github/workflows/` (repo actual, lihat method section 16).

### Backend
- Go lint (`go vet`, `golangci-lint`).
- `go test ./...` unit + integration.
- Swagger regenerate + check up-to-date (`swag init` diff).
- Build binary / Docker image.
- Deploy otomatis ke environment setelah test pass (SRS 34).

### Web (mobile-first fast-path)
- `npm run lint` (eslint).
- `npm run build` (Next.js / TypeScript).
- Optional: unit/component test.
- Deploy ke hosting (Vercel / Docker).

### iOS
- Build dengan `xcodebuild` / SPM.
- Unit test (`xctest`).
- UI test (XCUITest) — critical flows: Login → Create Task → AI → Task List → Complete.
- E2E contract run (P0 100% gate, freeze section 27).
- Distribution TestFlight (SRS 34).

## Release Gate (freeze section 27)
```yaml
release:
  p0: required true, passing 100%
  p1: required false
  p2: required false
  known_p0_failures: allowed false
```
P0 = 100% atau tidak release.

## E2E Environment (freeze section 5)
- Deterministic clock, tz, network, AI mock, notification control.
- Data reset sebelum suite.
- Failing test: investigate, jangan retry sambil lalu (freeze section 22).

## Agent Test Modification Policy (freeze section 23)
```yaml
agent_permissions:
  read_tests: true
  execute_tests: true
  modify_tests: false
  delete_tests: false
  skip_tests: false
  weaken_assertions: false
```
Ubah test hanya dgn human approval + SRS change.
