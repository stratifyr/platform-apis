# platform-apis

Backend for Stratifyr, built with the GoFr framework as a modular monolith. Each domain is self-contained so it can become its own microservice later.

## Layout

```
main.go                      # bootstrap: migrations, domain registration, middleware, run
internal/
  domains/
    account/                 # routes.go, migrations/, handlers/, services/, stores/
    portfolio/               # + client/
    security/                # + client/
    data/                    # + daemon/
  middlewares/               # unified JWT auth + RBAC middleware
  migrations/                # 000_all.go: combines domain migrations
configs/
  .env                       # committed template
  .test.env                  # local dev/test config
  *.local.env                # gitignored secrets
```

## Build & verify

```sh
make verify     # go build ./... + go vet ./... + golangci-lint run ./...
go test ./...
```

## Domains

Each domain exposes one composition root in `internal/domains/<module>/routes.go`:

```go
func Register(app *gofr.App)
```

`Register` builds the domain's stores, services, handlers, and clients, registers its routes, and applies domain-specific configuration. `account.Register` validates and decodes account config (`JWT_SECRET_KEY`, `PASSWORD_HMAC_SECRET_KEY`). `data.Register` also wires the market data providers and starts the job daemon via `app.OnStart`. `main.go` runs migrations, registers each domain, applies `middlewares.Auth(app)`, and runs the app.

Inside a domain:

```
routes.go → handlers → services → stores
```

Cross-domain calls use in-process client interfaces today (for example `portfolio/client` and `security/client`) and can be replaced with HTTP later. Domains never import another domain's internals; dependency direction is `account` → `portfolio/client` → `security/client`, and `data` → `security/client`.

## Auth

JWT auth and RBAC run in `internal/middlewares/auth.go` (`middlewares.Auth(app)`), applied once in `main.go`. It reads and validates the base64-decoded `JWT_SECRET_KEY`; tokens are verified as HS256. Public routes are `POST /login` and `POST /signup`; admin-only routes are listed in `rbacAPIs`. Read the authenticated user with `middlewares.GetUserID(ctx)`.

## Database & migrations

One MySQL schema and one Redis DB are used while running as a monolith. Each domain owns its migrations in `internal/domains/<module>/migrations/` (named by Unix timestamp, e.g. `1742025361.go`); `internal/migrations/000_all.go` combines them for `app.Migrate(migrations.All())`. A domain's stores own its tables — call another domain's client instead of querying its tables.

## Splitting a domain

Because domains meet only through `client` packages and `Register`:

1. Move `internal/domains/<module>` to a new service with its own `main.go` calling `Register` and running its migrations.
2. Copy `internal/middlewares/auth.go` and its `publicAPIs` / `rbacAPIs` entries into the new service, or put auth at the gateway.
3. Replace the in-process client with an HTTP client pointing at the new service.
4. Remove that domain's `Register(app)` call and folder from this repo.

See `AGENTS.md` for contribution and coding rules.
