# Repository Guidelines

Go HTTP API for the HMDTIF FILKOM UB website (Kabinet Bahtera Gatra 2026). Serves auth, news, aspirasi (student grievances), cabinet data, and file uploads to the Next.js frontend in `../WEB-HMDTIF`. Single binary, no front-end code here.

Module: `github.com/FabianTrafada/web-hmdtif-be` · port `8080` · Neon Postgres (`ap-southeast-1`, Singapore).

## Architecture & Data Flow

```
cmd/api/main.go
  config.Load()                     ← godotenv: .env.local, then .env
  store.NewPool()                   ← pgxpool, lazy (starts with DB suspended)
  storage.New()                     ← optional; failure only logs
  Deps{Pool, Storage}
  NewAPI(mux)                       ← huma on plain net/http.ServeMux
  RegisterA → RegisterB → RegisterFiles
  http.Server + SecurityHeaders wrapper
```

**Dependency injection is explicit and flat.** There is no container, no `wire`, no service structs, no repository interfaces. `main` builds one `*api.Deps` and hands it to three registration functions, which close over it:

```go
type Deps struct {
    Pool    *pgxpool.Pool
    Storage ObjectStore // nil when object storage is unconfigured
}
```

Store functions are plain package functions that take the pool as an argument — `store.ListNews(ctx, d.Pool, filter)`. The only interface in the tree is `api.ObjectStore` (`internal/api/files.go:23`), which exists so handlers do not import the S3 SDK.

**Request flow:** huma operation → handler closure `func(ctx, *in) (*out, error)` → `auth.MustUser(ctx)` for identity → `store.*` for data → `&out{Body: Envelope[X]{Data: ...}}`.

Errors are returned, never written to the response writer; huma serializes them.

**Middleware order is registration order** in `internal/api/api.go:32-37`: `auth.AttachUser()` then `withClientIP`. Both are app-wide.

## Key Directories

| Path | Purpose |
|---|---|
| `cmd/api/` | Server entry point. Boot order, route wiring, graceful shutdown. |
| `cmd/token/` | Dev-only cookie minter. Refuses to run when `APP_ENV=production`. |
| `internal/api/` | HTTP layer: huma operations, request/response structs, auth handlers, rate limiter, security headers. |
| `internal/store/` | Raw SQL against pgx. One file per domain. No ORM. |
| `internal/auth/` | JWT mint/parse, cookie helpers, `AttachUser` middleware, `CanWrite`/`IsMember` authorization. |
| `internal/config/` | Env loading. Fatals on missing `DATABASE_URL` or `JWT_SECRET`. |
| `internal/storage/` | Neon Object Storage (S3-compatible) wrapper. |
| `db/migrations/` | golang-migrate pairs: `NNN_<module>_<subject>.{up,down}.sql`. |
| `db/seed/` | Idempotent seed SQL, run in filename order. |

**Module ownership is contractual, stated in file headers.** Respect it:

- Module A (auth, news, aspirasi): `register_a.go`, `auth.go`, `news.go`, `aspirasi.go`, `store/{users,news,aspirasi}.go`, `db/migrations/001_a_users.*`, `db/seed/001_a.sql`
- Module B (cabinet: departments, staff, bidang, fokus-kerja, program-kerja): `register_b.go`, `store/cabinet.go`, `internal/api/cabinet.go`, `db/migrations/002_b_cabinet.*`, `db/seed/002_b.sql`
- Files slice: `files.go`, `register_files.go`, `storage.go`
- Shared, requires agreement before editing: `api.go`, `response.go`, `security.go`, `ratelimit.go`, `config.go`, `auth/*`, `cmd/*`, `000_core.*`

`internal/api/register_b.go` currently holds an **empty `RegisterB` stub** — module B is unassigned work. `cmd/api/main.go:46` calls it between A and Files; the signature `func RegisterB(api huma.API, d *Deps)` must not change.

## Development Commands

All backend tasks require `$HOME/go/bin` on `PATH` (`air`, `task`, `migrate` live there).

```bash
export PATH="$HOME/go/bin:$PATH"

task dev            # air hot reload → ./tmp/api
task run            # go run ./cmd/api (no reload)
task migrate        # golang-migrate up   (uses DATABASE_URL_UNPOOLED)
task migrate:down   # roll back exactly one migration
task seed           # psql every db/seed/*.sql in filename order
task token EMAIL=infokom@hmdtif.test   # print a session cookie
task fmt            # gofmt -l -w .
task vet            # go vet ./...
task test           # go test ./... (currently no test files)
task docs           # xdg-open http://localhost:8080/docs
```

Without `task`: `go run ./cmd/api`, `go build -o ./tmp/api ./cmd/api`.

Swagger UI at `/docs`, OpenAPI JSON at `/openapi.json`.

## Code Conventions & Common Patterns

**Language split.** All identifiers and comments in Indonesian (`cfg`, `pool`, `bergetar`, `galat`); error `detail` strings are Indonesian sentences for end users. Match this in new code.

**Handler registration** — huma operation plus typed structs:

```go
huma.Register(api, huma.Operation{
    OperationID: "staff-create",
    Method:      http.MethodPost,
    Path:        "/api/staff",
    Tags:        []string{"cabinet"},
    Security:    session, // []map[string][]string{{"session": {}}}
}, c.createStaff)
```

**`Security:` is documentation only.** huma never rejects an unauthenticated request. Every protected handler must call `auth.MustUser(ctx)` (returns `ErrNoSession`) or `auth.FromContext(ctx)` and return `huma.Error401Unauthorized(...)` itself.

**Authorization lives in one map** — `internal/auth/auth.go:125`:

```go
var writeCapability = map[string][]string{
    "news":     {"infokom"},
    "files":    {"infokom", "psdm", "bisnis", "pit"},
    "aspirasi": {"advokesma", "senat"},
    "links":    {"bisnis", "pit"},
}
```

Change permissions there, never inside a handler. `auth.CanWrite(u, resource, rowDeptID)` allows: admin → always; slug in the list → yes; otherwise the row's `department_id` must equal `u.DeptID`. For read-only membership checks use `auth.IsMember(u, "advokesma", "senat")`.

**Responses** — always wrapped:

```go
type Envelope[T any] struct {
    Data T     `json:"data"`
    Meta *Meta `json:"meta,omitempty"`
}
```

Lists embed `PageInput` (`page` default 1, `limit` default 25, max 100) and return `NewMeta(total, page, limit)`. JSON fields are snake_case.

**Errors** — never invent an envelope; use huma's RFC 9457 helpers with a specific Indonesian `detail`:

```go
huma.Error401Unauthorized("belum login")
huma.Error403Forbidden("tidak berhak menulis berita")
huma.Error404NotFound("berita tidak ditemukan")
```

Map store sentinels explicitly: `errors.Is(err, store.ErrNotFound)` → 404, `store.ErrInvalidCredentials` → 401.

**SQL** — raw strings with `$1..$n`, dynamic filters appended with `fmt.Sprintf("... = $%d", len(args))`. No ORM, no sqlc, no query builder, no transactions (every store call is one statement). Lists issue **two** queries (count, then page) rather than a window function. Column sets are constants so list payloads stay lean (`newsListColumns` omits `body`).

**Not-found and conflicts.** Convert `pgx.ErrNoRows` → `store.ErrNotFound` in the scan helper; convert `pgx` `23505` via `isUniqueViolation(err)` and retry slug generation up to 20 attempts. Other Postgres error codes are unmapped and surface as 500 — if you need to handle one, do it in the store layer.

**Cookies.** Never call `w.Header().Set`; huma owns the writer. Return the header as a struct field:

```go
type loginOutput struct {
    SetCookie string `header:"Set-Cookie"`
    Body      Envelope[SessionUser]
}
```

Session cookie: name `session`, `HttpOnly`, `SameSite=Lax`, `Path=/`, `MaxAge` 28800, `Secure` only when `APP_ENV=production`.

**Password hashing happens in SQL**, not Go — `password_hash = crypt($2, password_hash)` against pgcrypto. Do not add bcrypt.

**Optional dependencies degrade, not crash.** `storage.New` failing only logs; `Deps.Storage` stays nil and `registerFiles` returns early, so `/api/files*` simply does not exist in OpenAPI.

## Important Files

| File | Why it matters |
|---|---|
| `cmd/api/main.go` | Boot order and the contractual `RegisterA → RegisterB → RegisterFiles` sequence. |
| `internal/api/api.go` | `Deps` definition, huma config, Swagger renderer override, global middleware. Adding a `Deps` field affects every module. |
| `internal/api/response.go` | `Envelope`, `Meta`, `PageInput`, `NewMeta`. |
| `internal/auth/auth.go` | JWT claims, `Mint`/`Parse`, `writeCapability`, `CanWrite`, `IsMember`. |
| `internal/auth/middleware.go` | Cookie set/clear, `AttachUser`, `CookieName`, `CookieTTL`. |
| `internal/store/pool.go` | Pool limits tuned for Neon/PgBouncer (MaxConns 10, lazy connect). |
| `internal/api/security.go` | Security headers; CSP suppressed for `/docs`, `/openapi`, `/schemas`. |
| `internal/api/ratelimit.go` | In-process fixed-window limiter; login 5/min, aspirasi 3/min. |
| `internal/config/config.go` | Env contract and fatal checks. |
| `Taskfile.yml`, `.air.toml` | Every runnable command. |
| `JOBDESK-B-Naufal.pdf` | The file-ownership contract for module B. Read before touching cabinet work. |

## Runtime/Tooling Preferences

- **Go**: `go.mod` declares `go 1.26.11` with **no `toolchain` line**; `GOTOOLCHAIN=auto` downloads the matching toolchain. Do not lower the directive.
- **Dependencies are frozen.** `github.com/danielgtaylor/huma/v2`, `jackc/pgx/v5`, `golang-jwt/jwt/v5`, `google/uuid`, `joho/godotenv`, and `aws-sdk-go-v2` (storage). Explicitly banned: ORM, sqlc, Redis, Docker, Fiber, swaggo, testify. **Do not edit `go.mod`/`go.sum`** — adding a dependency requires the integrator.
- **Runtime is Go only.** `package.json` and `node_modules/` exist at the root solely for the Neon CLI (`@neon/config`, `@neon/env`); they are not the application runtime and `neon.ts` only declares bucket/realtime policy.
- **Two database URLs, not interchangeable:**
  - `DATABASE_URL` — pooled (host ends `-pooler`), used by the running server.
  - `DATABASE_URL_UNPOOLED` — direct, used by `task migrate` and `task seed` because DDL, advisory locks, and multi-statement sessions break through a transaction-mode pooler.
- **Env names** (never commit real values). In `.env.example`: `PORT` (default 8080), `APP_ENV`, `DATABASE_URL` **required**, `DATABASE_URL_UNPOOLED`, `JWT_SECRET` **required**. Written to `.env.local` by `neon deploy`, not templated: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_ENDPOINT_URL_S3`, `AWS_REGION`, `NEON_BUCKET`. `.env.local` wins over `.env`; process env always wins over both.
- **This directory is not a git repo.** There is no history, no blame, no diff — changes are unrecoverable unless backed up. Treat edits accordingly.
- `.air.toml` prints `build.bin is deprecated; set build.entrypoint instead` on every start. Harmless; `entrypoint = ["./tmp/api"]` is the modern key if you touch it.
- **Rate limiting collapses behind a proxy.** `withClientIP` reads `ctx.RemoteAddr()` only — no `X-Forwarded-For` — so all traffic arriving through the Next.js `/api/*` rewrite shares one bucket. Keep that in mind before tightening limits.

## Testing & QA

**Stdlib `testing` only.** No testify (banned in `go.mod`), no mocks framework, no fixtures. Run everything with:

```bash
task test        # go test ./...
go test ./internal/auth/ -v -run TestCanWrite   # one test
go test ./... -race
```

Covered today — pure logic, no database, no HTTP server:

| Package | File | Guards |
|---|---|---|
| `internal/auth` | `auth_test.go` | `CanWrite`/`IsMember` authorization matrix (admin, capability, dept-own), JWT roundtrip, rejection of expired / tampered / wrong-secret / `alg:none` tokens, `MustUser` without session |
| `internal/api` | `response_test.go` | `NewMeta` page arithmetic, `PageInput.Offset` |
| `internal/api` | `ratelimit_test.go` | limit boundary, per-IP isolation, window recovery |
| `internal/api` | `security_test.go` | security headers, CSP suppressed on `/docs` `/openapi` `/schemas`, HSTS production-only |
| `internal/store` | `news_test.go` | `slugify`, `slugCandidate`, `isUniqueViolation` |

Tests use table-driven subtests with Indonesian case names. Anything touching `Mint`/`Parse` must call `t.Setenv("JWT_SECRET", ...)` first — `secret()` panics when the variable is empty, and `t.Setenv` forbids `t.Parallel`.

**Not covered:** all `store` functions that hit Postgres, every HTTP handler end-to-end, and the `files`/storage slice. There is no CI, no pre-commit hook, and no coverage tooling, so those paths are still verified by hand:

```bash
go build ./... && go vet ./...          # must be clean before handoff
task dev                                 # confirm the server starts
curl -s localhost:8080/openapi.json | jq '.paths | keys'   # route inventory
task token EMAIL=infokom@hmdtif.test     # mint a cookie for protected calls
curl -H "Cookie: session=<value>" -H 'Content-Type: application/json' \
     -X PATCH localhost:8080/api/staff/<id> -d '{"position":"X"}'
```

Authorization changes must be proven with the full matrix: own department → 200, other department → 403, no cookie → 401.

New tests must fail when the behaviour breaks — verify by mutating the source in a scratch copy, not by trusting a green run. Integration tests against a live Neon branch are acceptable; there is no local Postgres server, only `psql` as a client, so keep DB-backed tests out of the default `go test ./...` path if you add them.
