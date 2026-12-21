# AGENTS.md

Coding guidance for agents working in `platform-apis`, the Stratifyr backend built with the GoFr framework. See [`README.md`](./README.md) for layout, architecture overview, and how to split a domain into a service. When unsure about any GoFr behavior, refer to https://gofr.dev/llms-full.txt.

## Commands

```sh
gofmt -w <changed files>   # format changed Go files
make verify                # go build ./... + go vet ./... + golangci-lint run ./...
go test ./...
```

## Rules

### Domains are self-contained

Code lives under `internal/domains/<module>/` with `routes.go`, `migrations/`, `handlers/`, `services/`, `stores/`, and optional `client/`. Auth middleware lives in `internal/middlewares/`.

### Cross-domain calls go through `client` only

Allowed direction: `account` → `portfolio/client`, `portfolio` → `security/client`. Never import another domain's `handlers`, `services`, `stores`, or `migrations`. Keep dependencies one-way and acyclic; `security` imports neither `portfolio` nor `account`.

### Clients are the boundary

A client holds a narrow interface and constructs its dependencies internally. Re-export returned handler models as type aliases (`type Metric = handlers.Metric`) so consumers never import another domain's handlers.

### Wiring lives in `routes.go`

`Register(app *gofr.App)` builds stores, services, handlers, and clients, registers config/services, and registers routes. `account.Register` validates and decodes account config (`JWT_SECRET_KEY`, `PASSWORD_HMAC_SECRET_KEY`). `main.go` only runs migrations, calls each `Register`, applies `middlewares.Auth(app)`, and runs the app.

### Layering

`routes.go` → `handlers` → `services` → `stores`. Handlers bind HTTP and shape responses; services hold business logic; stores own SQL/Redis. Keep `client/` as the public interface for other domains.

### Handler models use `FromModel`

Request/response models live in the domain's `handlers` package. Convert service models with `new(Model).FromModel(serviceModel)`. Place `FromModel` methods below the handler methods.

### JWT auth in one middleware

`middlewares.Auth(app)` in `internal/middlewares/auth.go` reads and validates the base64 `JWT_SECRET_KEY`, then validates `Authorization: Bearer <JWT>` as HS256 (`sub` is numeric user ID, `role` is the user role). Only `publicAPIs` skip auth; update `publicAPIs` / `rbacAPIs` there when adding a public or admin-only route. Read the user ID with `middlewares.GetUserID(ctx)`. Do not add per-domain middleware.

### Migrations are domain-owned

Put timestamped migrations in `internal/domains/<module>/migrations/` and combine them in `internal/migrations/000_all.go`. A domain's stores own its tables; never query another domain's tables.

### Config stays with its domain

Domain-specific env vars are read in that domain's `Register` or services. Add env vars to `configs/.env` and `configs/.test.env`.

### Style

Follow surrounding code and naming. Keep `gofmt` and import order (stdlib, third-party, `github.com/stratifyr/platform-apis/...`). Avoid `//nolint` unless unavoidable, and always include a reason.
