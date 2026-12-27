# go-create-service

CLI generator for Go backend projects. It creates either a single service or a small microservice
workspace, and later adds modules (model, core, handler, repository) to a single service.

Interactive prompts use [promptui](https://github.com/manifoldco/promptui) (single-choice menus) and
[survey](https://github.com/AlecAivazis/survey) (text input, confirm, transport multi-select).
Every prompt can be skipped with a flag.

## Kebutuhan

- **Go 1.26.11 atau lebih baru** (sesuai `go.mod`; cek dengan `go version`). Go 1.21+ dengan
  `GOTOOLCHAIN=auto` (bawaan resmi) akan mengunduh versi yang dibutuhkan sendiri.
- Git, kalau memakai opsi Git.

## Build untuk semua OS

```bash
bash build.sh      # atau: make build-all
```

Hasilnya di `dist/`:

| File | Untuk |
|---|---|
| `go-create-service-windows-amd64.exe` | Windows 64-bit |
| `go-create-service-windows-arm64.exe` | Windows ARM |
| `go-create-service-linux-amd64` | Linux 64-bit |
| `go-create-service-linux-arm64` | Linux ARM |
| `go-create-service-darwin-amd64` | Mac Intel |
| `go-create-service-darwin-arm64` | Mac Apple Silicon |

Di Linux/macOS jalankan `chmod +x` dulu pada file-nya.

## Build untuk mesin ini saja

```bash
go mod tidy
go install -trimpath .     # pasang ke $(go env GOPATH)/bin
# atau, tanpa install (Git Bash / Linux / macOS):
go build -trimpath -o "bin/go-create-service$(go env GOEXE)" .
```

`make build` / `make install` sama saja, kalau `make` tersedia.

## go-paw-kit

Project hasil generate memakai `github.com/dwi-mahardika05/go-paw-kit` v0.3.0 untuk `lifecycle` dan `breaker`
(tidak di-copy lagi ke tiap project). Push dan tag kit itu dulu. Sebelum dipublish, atau saat
mengembangkan kit, arahkan ke folder lokal:

```bash
go-create-service --kit-path ../go-paw-kit     # atau: export GO_PAW_KIT=/d/work/go-paw-kit
```

Itu menambah `replace` di `go.mod`. Hapus baris tersebut sebelum commit/CI. `docker build` tidak bisa
membaca folder di luar project, jadi untuk Docker kit harus sudah dipublish.

## Catatan Git Bash (Windows)

Git Bash (mintty) memberi program Windows sebuah pipe, bukan console, sehingga menu tombol panah
tidak bisa jalan tanpa `winpty`. Generator sekarang mendeteksinya dan otomatis memakai prompt bernomor
(ketik angka lalu Enter), jadi `winpty` tidak perlu. Ingin menu panah di Git Bash? Jalankan
`winpty go-create-service`. Prompt bernomor bisa dipaksa dengan `--plain`.

Project hasil generate menyertakan `Makefile`; Git Bash tidak membawa `make`. Pasang `make`, atau
jalankan perintah di dalam Makefile secara manual.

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
| `--name` | lowercase letters, digits, `_` and `-` (spaces become `_`; database and proto names use `_` for `-`) |
| `--repo` | repo URL without `http(s)://` (used as the Go module path); last segment follows the same naming rule as `--name` |
| `--use-git` | `true`/`false` |
| `--layout` | `custom`, `standard`, `clean`, `feature-based` |
| `--transport` | comma list of `rest,grpc,graphql,websocket,soap` |
| `--framework` | `chi` (default), `stdlib`, `gin`, `echo`, `fiber` |
| `--db` | `none`, `postgres`, `mysql`, `mongodb` |
| `--redis` | include Redis cache |
| `--kit-path` | local go-paw-kit folder (default `$GO_PAW_KIT`) |
| `--plain` | numbered prompts instead of arrow-key menus |
| `--out` | parent directory; the project is created in `<out>/<name>` (default `.`, `~` is expanded) |

## Add a module

Run this inside a single-service project (the project root or any folder below it). It never prompts
and accepts no other flags:

```bash
go-create-service -m order_item
```

The module name accepts lowercase letters, digits, `_` and `-` (`order-item` becomes `order_item`). Spaces are rejected, not converted
(`-m "order item"` and `-m order item` both fail), and so are uppercase letters, a name that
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

Generated projects target Go 1.26.11 and include, for every server: lifecycle management with graceful shutdown and
a circuit breaker (both from go-paw-kit), panic recovery and health endpoints.

Database projects, single and microservice alike, ship the same migrations: the schema (`users`, `roles`,
`permissions`, `role_permissions`, `user_roles`, `refresh_tokens`, `oauth_providers`, `user_identities`,
`audit_logs`) and seed data (`admin`/`user` roles with their permissions, Google and GitHub provider rows, and the
default admin `admin@example.com` / `admin`, which must be changed at first login).
The microservice concept always uses a database (default postgres) because `user_svc` stores accounts, roles,
sessions and OAuth identities.

### The user module (single service)

A single service that has a database **and** the `rest` transport also gets the user module built in, using the same
domain, core and repository code as `user_svc` (the templates are shared, so the two cannot drift apart):

- registration, login with account lockout, refresh-token rotation with reuse detection, logout, password change;
- OAuth sign-in with Google and GitHub, with a signed state value and a state cookie, behind a circuit breaker;
- roles and permissions (`user:list`, `user:read`, `user:delete`, `role:read`, `role:manage`, `role:assign`), checked
  in the core and again as an early exit in the HTTP layer; soft deletes and an audit log;
- a REST handler (`/api/v1/auth/*`, `/api/v1/me`, `/api/v1/users`, `/api/v1/roles`, documented in `swagger.yaml`)
  written against `net/http` and attached with `Mount`, so it behaves the same with chi, stdlib, gin, echo and fiber;
- middleware in the project's middleware folder: `Authenticate`, `RequirePasswordChanged`, `RequirePermission`,
  `SecureHeaders` and `Chain`, to protect your own routes.

Where the files go follows the layout (for example `core/user_*.go`, `model/user.go`, `repository/user.go`,
`handler/user.go` and `handler/middleware/auth.go` in `custom`; `internal/user/{domain,app,infra,transport}` in
`feature-based`). `JWT_SECRET` (at least 32 characters) is required at startup, and the seeded admin must change its
password before it can use any route except `/me` and `/me/password`. With a database but without `rest` (for example
gRPC only) the project gets the schema and seed only.

The user module is generated at creation time. `-m` does not add it to an existing project, and the names it uses
(`user`, `role`, `principal`, `identity`, `refresh_token`, `audit_entry`, `token`, `provider`, `audit`,
`permission`) cannot be used as module names.

Modules made with `-m` use the framework's own routing and are public by default. Protect them by mounting a
`net/http` handler with `middleware.Chain(...)`, or with your framework's middleware.

## Development

Templates live in `internal/generator/templates` and are embedded with `go:embed`:

- `single/` and `micro/` for the two concepts (single reuses the migrations and the domain, core and repository
  templates in `micro/user/`, parameterized through `Data.U`, so the two cannot drift),
- `common/` for the gRPC server both share,
- `module/` for `-m`.

Generated Go files are passed through `go/format`, so a syntax error in a template prints a warning naming the file.