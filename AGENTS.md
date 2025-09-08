# Repository Guidelines

## Project Structure & Module Organization
- `cmd/calendarsync/`: Go entrypoint and HTTP server (`main.go`).
- `internal/`: Shared Go packages (add new backend modules here).
- `web/`: Vite + React app. Source in `web/src`; production assets in `web/dist`.
- `makefile`: Top-level build for frontend + backend.
- `calendarsync`: Built binary (local artifact after build).

## Build, Test, and Development Commands
- `make build`: Install web deps, build frontend, then compile Go binary to `./calendarsync`.
- Manual build:
  - `cd web && npm ci && npm run build`
  - `go build -o calendarsync ./cmd/calendarsync`
- Run server: `./calendarsync` (serves `web/dist` at `http://localhost:8080`).
- Frontend dev: `cd web && npm run dev` (Vite dev server). Use this during UI work; the Go server serves built assets only.

## Coding Style & Naming Conventions
- Go: Format with `gofmt` (tabs). Packages lowercase; exported names `CamelCase`; files lowercase (tests end with `_test.go`).
- TypeScript/React: 4-space indent. Components `PascalCase`; hooks `useX`; utility modules `camelCase.ts`. Run `npm run lint` in `web`.
- Imports: Keep paths stable and avoid unused/aliased imports.

## Testing Guidelines
- Go: Place tests next to code as `*_test.go`. Run `go test ./...` (coverage: `go test -cover ./...`). Prefer table-driven tests with `t.Run`.
- Web: No runner configured yet. If adding tests, use Vitest + Testing Library; colocate as `*.test.tsx`.

## Commit & Pull Request Guidelines
- Commits: Use Conventional Commits (e.g., `feat(web): add counter`, `fix(api): health route`). Keep messages imperative and scoped.
- PRs: Include a clear summary, linked issues, screenshots for UI changes, and testing steps. Call out breaking changes/migrations.

## Security & Configuration Tips
- Never commit secrets. Prefer environment variables (e.g., `os.Getenv`) when adding config.
- Do not edit `web/dist` directly; source of truth is `web/src`.
- Server listens on `:8080` by default; update in code or via env when configuration is introduced.

