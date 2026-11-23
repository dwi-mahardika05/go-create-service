# go-create-service

CLI generator for Go backend projects. It creates either a single service or a small microservice
workspace, and later adds modules (model, core, handler, repository) to a single service.

Interactive prompts use [promptui](https://github.com/manifoldco/promptui) (single-choice menus) and
[survey](https://github.com/AlecAivazis/survey) (text input, confirm, transport multi-select).
Every prompt can be skipped with a flag.

## Install

```bash
go install github.com/dwi.mahardika/go-create-service@latest   # replace with your real module path
# or, from a clone:
go mod tidy
go build -o go-create-service .
```

## Create a project

```bash
go-create-service                              # fully interactive
go-create-service --concept single --name orders --layout clean \
  --transport rest,grpc --framework chi --db postgres --redis --repo github.com/acme/orders
go-create-service --concept microservice --name shop --db postgres
```

| Flag | Values |
|---|---|
| `--concept` | `single`, `microservice` |
| `--name` | lowercase letters, digits and `_` (spaces become `_`, no hyphens) |
| `--repo` | repo URL without `http(s)://` (used as the Go module path); last segment follows the same naming rule as `--name` |
| `--use-git` | `true`/`false` |
| `--layout` | `custom`, `standard`, `clean`, `feature-based` |
| `--transport` | comma list of `rest,grpc,graphql,websocket,soap` |
| `--framework` | `chi` (default), `stdlib`, `gin`, `echo`, `fiber` |
| `--db` | `none`, `postgres`, `mysql`, `mongodb` |
| `--redis` | include Redis cache |
| `--out` | parent directory; the project is created in `<out>/<name>` (default `.`, `~` is expanded) |

## Add a module

Run this inside a single-service project (the project root or any folder below it). It never prompts
and accepts no other flags:

```bash
go-create-service -m order_item
```

The module name accepts lowercase letters, digits and `_` only. Spaces are rejected, not converted
(`-m "order item"` and `-m order item` both fail), and so are hyphens, uppercase letters, a name that
ends in `_test` or a GOOS/GOARCH word (Go treats `*_linux.go` and `*_test.go` specially), and names over 40
characters. Modules are for single-service projects only; a microservice workspace is refused.

Files are named after the module and placed according to the project's layout:

| Layout | model | core | repository | handler |
|---|---|---|---|---|
| `custom` | `model/` | `core/` | `repository/` | `handler/` |
| `standard` | `internal/model/` | `internal/service/` | `internal/repository/` | `internal/transport/` |
| `clean` | `domain/` | `usecase/` | `repository/` | `adapter/` |
| `feature-based` | `internal/<module>/domain/` | `internal/<module>/app/` | `internal/<module>/infra/` | `internal/<module>/transport/` |

For `order_item` in a `custom` project that is `model/order_item.go`, `core/order_item.go`,
`repository/order_item.go` and `handler/order_item.go`.

What each file contains:

- **model**: the entity (`id`, `name`, `created_at`, `updated_at`); add your own fields.
- **core**: `OrderItemService` (create, get, list, update, delete) and the `OrderItemStore` interface it needs.
- **repository**: an implementation of that store for the project's database (PostgreSQL, MySQL, MongoDB), or an
  in-memory one when the project has no database. Deletes are soft, like the built-in tables.
- **handler**: REST endpoints `GET/POST /api/v1/order-items` and `GET/PUT/DELETE /api/v1/order-items/{id}` for the
  project's HTTP framework. Only generated when the project has the `rest` transport.
- **migration** (databases only): `<next number>_create_order_items.sql` (or `.js` for MongoDB) next to the
  existing migrations, with the table or collection in the same conventions as the init migration.

Existing files are never overwritten: if any target file already exists, nothing is written. The command prints
the few lines to add to the project's `server.go` to wire the module in; it does not edit your code.

The command reads `.go-create-service.json` in the project root (written at creation time) to learn the layout,
framework, transports and database. Projects created before that file existed are detected from their folder
structure.

## Generated projects

Generated projects target Go 1.26.11 and include, for every server: lifecycle management with graceful shutdown,
a circuit breaker package, panic recovery and health endpoints.

Database projects, single and microservice alike, ship the same migrations: the schema (`users`, `roles`,
`permissions`, `role_permissions`, `user_roles`, `refresh_tokens`, `oauth_providers`, `user_identities`,
`audit_logs`) and seed data (`admin`/`user` roles with their permissions, Google and GitHub provider rows, and the
default admin `admin@example.com` / `admin`, which must be changed at first login). The sign-in and access-control
code lives in the microservice concept's `user_svc`; a single service gets the schema and seed only.
The microservice concept always uses a database (default postgres) because `user_svc` stores accounts, roles,
sessions and OAuth identities.

## Development

Templates live in `internal/generator/templates` and are embedded with `go:embed`:

- `single/` and `micro/` for the two concepts (single reuses the migrations in `micro/user/`, so the schema
  cannot drift between them),
- `common/` for files both share,
- `module/` for `-m`.

Generated Go files are passed through `go/format`, so a syntax error in a template prints a warning naming the file.
