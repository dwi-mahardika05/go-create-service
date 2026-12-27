package generator

import (
	"github.com/yourname/go-create-service/internal/config"
)

func singlePlan(d Data) []entry {
	L := d.L
	p := []entry{
		{"single/go.mod.tmpl", "go.mod"},
		{"single/main.go.tmpl", L.Main},
		{"single/config.go.tmpl", L.Config + "/config.go"},
		{"single/constants.go.tmpl", L.Constants + "/errors.go"},
		{"single/greeting.go.tmpl", L.Domain + "/greeting.go"},
		{"single/greeter.go.tmpl", L.Core + "/greeter.go"},
		{"single/server.go.tmpl", L.Server + "/server.go"},
		{"single/env.example.tmpl", ".env.example"},
		{"single/gitignore.tmpl", ".gitignore"},
		{"single/Makefile.tmpl", "Makefile"},
		{"single/readme.md.tmpl", "readme.md"},
	}
	p = append(p,
		entry{"common/lifecycle.go.tmpl", L.Lifecycle + "/lifecycle.go"},
		entry{"common/breaker.go.tmpl", L.Breaker + "/breaker.go"},
	)
	if d.HTTP {
		p = append(p,
			entry{"single/router_" + d.Framework + ".go.tmpl", L.Router + "/router.go"},
			entry{"single/register.go.tmpl", L.Router + "/register.go"},
			entry{"single/middleware.go.tmpl", L.Middleware + "/logging.go"},
		)
	}
	if d.REST {
		restTmpl := "single/rest_nethttp.go.tmpl"
		switch d.Framework {
		case "gin":
			restTmpl = "single/rest_gin.go.tmpl"
		case "echo":
			restTmpl = "single/rest_echo.go.tmpl"
		case "fiber":
			restTmpl = "single/rest_fiber.go.tmpl"
		}
		p = append(p,
			entry{restTmpl, L.Rest + "/handler.go"},
			entry{"single/dto.go.tmpl", L.Dto + "/response.go"},
			entry{"single/swagger.yaml.tmpl", "swagger.yaml"},
			entry{"single/swagger-ui.html.tmpl", "static/swagger-ui/index.html"},
		)
	}
	if d.GraphQL {
		p = append(p, entry{"single/graphql.go.tmpl", L.GraphQL + "/handler.go"})
	}
	if d.WebSocket {
		p = append(p, entry{"single/websocket.go.tmpl", L.WS + "/handler.go"})
	}
	if d.SOAP {
		p = append(p, entry{"single/soap.go.tmpl", L.SOAP + "/handler.go"})
	}
	if d.GRPC {
		p = append(p,
			entry{"single/grpc.go.tmpl", L.GRPC + "/service.go"},
			entry{"common/grpcserver.go.tmpl", L.GRPC + "/server.go"},
			entry{"single/hello.proto.tmpl", "proto/hello.proto"},
		)
	}
	if d.DB != "" {
		p = append(p,
			entry{"single/db_" + dbKind(d) + ".go.tmpl", L.DB + "/db.go"},
			entry{"single/repository_" + dbKind(d) + ".go.tmpl", L.Repo + "/repository.go"},
		)
		ext, kind := "sql", d.DB
		if d.DB == config.DBMongo {
			ext = "js"
		}
		// Same schema and seed as user_svc in the microservice concept (users, roles, permissions,
		// sessions, OAuth identities, audit log), so both concepts share one set of templates.
		p = append(p,
			entry{"micro/user/migration_" + kind + "_init." + ext + ".tmpl", L.DB + "/migrations/00001_init." + ext},
			entry{"micro/user/migration_" + kind + "_seed." + ext + ".tmpl", L.DB + "/migrations/00002_seed." + ext},
		)
	}
	if d.UserFeature {
		// The user module: accounts, roles and permissions, sessions, OAuth sign-in and an audit log.
		// Domain, core and repository are the same templates user_svc uses in the microservice concept.
		U := d.UL
		p = append(p,
			entry{"micro/user/domain.go.tmpl", U.Domain + "/user.go"},
			entry{"micro/user/store.go.tmpl", U.Core + "/user_store.go"},
			entry{"micro/user/service.go.tmpl", U.Core + "/user_service.go"},
			entry{"micro/user/acl.go.tmpl", U.Core + "/user_acl.go"},
			entry{"micro/user/oauth.go.tmpl", U.Core + "/user_oauth.go"},
			entry{"micro/user/repository_" + dbKind(d) + ".go.tmpl", U.Repo + "/user.go"},
			entry{"single/user_handler.go.tmpl", U.Handler + "/user.go"},
			entry{"single/auth_middleware.go.tmpl", L.Middleware + "/auth.go"},
		)
	}
	if d.Redis {
		p = append(p,
			entry{"single/cache.go.tmpl", L.Cache + "/cache.go"},
			entry{"single/redis.go.tmpl", L.Redis + "/redis.go"},
		)
	}
	if d.DB != "" || d.Redis {
		p = append(p, entry{"single/docker-compose.yml.tmpl", "docker-compose.yml"})
	}
	return p
}

func microPlan(d Data) []entry {
	p := []entry{
		{"micro/go.work.tmpl", "go.work"},
		{"micro/env.example.tmpl", ".env.example"},
		{"micro/gitignore.tmpl", ".gitignore"},
		{"micro/Makefile.tmpl", "Makefile"},
		{"micro/readme.md.tmpl", "readme.md"},
		{"micro/Dockerfile.tmpl", "Dockerfile"},
		{"micro/docker-compose.yml.tmpl", "docker-compose.yml"},

		// hello_svc: owns its contract in hello_svc/api (a Go module of its own)
		{"micro/hello/go.mod.tmpl", "hello_svc/go.mod"},
		{"micro/hello/api.go.mod.tmpl", "hello_svc/api/go.mod"},
		{"micro/hello/hello.proto.tmpl", "hello_svc/api/proto/hello/v1/hello.proto"},
		{"micro/hello/Makefile.tmpl", "hello_svc/Makefile"},
		{"micro/hello/main.go.tmpl", "hello_svc/main.go"},
		{"micro/hello/config.go.tmpl", "hello_svc/config/config.go"},
		{"micro/hello/greeter.go.tmpl", "hello_svc/core/greeter.go"},
		{"micro/hello/handler.go.tmpl", "hello_svc/handler/handler.go"},
		{"micro/hello/server.go.tmpl", "hello_svc/server/server.go"},
		{"common/grpcserver.go.tmpl", "hello_svc/server/grpc.go"},
		{"common/lifecycle.go.tmpl", "hello_svc/lifecycle/lifecycle.go"},
		{"common/breaker.go.tmpl", "hello_svc/breaker/breaker.go"},

		// user_svc: owns its contract in user_svc/api
		{"micro/user/go.mod.tmpl", "user_svc/go.mod"},
		{"micro/user/api.go.mod.tmpl", "user_svc/api/go.mod"},
		{"micro/user/user.proto.tmpl", "user_svc/api/proto/user/v1/user.proto"},
		{"micro/user/Makefile.tmpl", "user_svc/Makefile"},
		{"micro/user/main.go.tmpl", "user_svc/main.go"},
		{"micro/user/config.go.tmpl", "user_svc/config/config.go"},
		{"micro/user/domain.go.tmpl", "user_svc/domain/domain.go"},
		{"micro/user/store.go.tmpl", "user_svc/core/store.go"},
		{"micro/user/service.go.tmpl", "user_svc/core/service.go"},
		{"micro/user/acl.go.tmpl", "user_svc/core/acl.go"},
		{"micro/user/oauth.go.tmpl", "user_svc/core/oauth.go"},
		{"micro/user/handler.go.tmpl", "user_svc/handler/handler.go"},
		{"micro/user/interceptor.go.tmpl", "user_svc/handler/interceptor.go"},
		{"micro/user/server.go.tmpl", "user_svc/server/server.go"},
		{"common/grpcserver.go.tmpl", "user_svc/server/grpc.go"},
		{"common/lifecycle.go.tmpl", "user_svc/lifecycle/lifecycle.go"},
		{"common/breaker.go.tmpl", "user_svc/breaker/breaker.go"},
		{"micro/user/db_" + dbKind(d) + ".go.tmpl", "user_svc/db/db.go"},
		{"micro/user/repository_" + dbKind(d) + ".go.tmpl", "user_svc/repository/store.go"},

		// gateway
		{"micro/gateway/go.mod.tmpl", "gateway/go.mod"},
		{"micro/gateway/main.go.tmpl", "gateway/main.go"},
		{"micro/gateway/credential.go.tmpl", "gateway/credential/credential.go"},
		{"micro/gateway/security.go.tmpl", "gateway/security/auth.go"},
		{"micro/gateway/clients.go.tmpl", "gateway/service/clients.go"},
		{"micro/gateway/handler.go.tmpl", "gateway/handler/handler.go"},
		{"micro/gateway/response.go.tmpl", "gateway/utils/response.go"},
		{"micro/gateway/server.go.tmpl", "gateway/server/server.go"},
		{"micro/gateway/external.go.tmpl", "gateway/external/doc.go"},
		{"micro/gateway/swagger.yaml.tmpl", "gateway/swagger.yaml"},
		{"micro/gateway/swagger-ui.html.tmpl", "gateway/static/swagger-ui/index.html"},
		{"micro/gateway/env.example.tmpl", "gateway/.env.example"},
		{"common/lifecycle.go.tmpl", "gateway/lifecycle/lifecycle.go"},
		{"common/breaker.go.tmpl", "gateway/breaker/breaker.go"},
	}

	// Schema and seed data live in migrations, never in code.
	if d.DB == config.DBMongo {
		p = append(p,
			entry{"micro/user/migration_mongodb_init.js.tmpl", "user_svc/db/migrations/00001_init.js"},
			entry{"micro/user/migration_mongodb_seed.js.tmpl", "user_svc/db/migrations/00002_seed.js"},
		)
	} else {
		p = append(p,
			entry{"micro/user/migration_" + d.DB + "_init.sql.tmpl", "user_svc/db/migrations/00001_init.sql"},
			entry{"micro/user/migration_" + d.DB + "_seed.sql.tmpl", "user_svc/db/migrations/00002_seed.sql"},
		)
	}
	return p
}

// dbKind maps postgres and mysql to the shared database/sql templates.
func dbKind(d Data) string {
	if d.DB == config.DBMongo {
		return "mongodb"
	}
	return "sql"
}
