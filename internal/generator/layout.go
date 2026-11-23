package generator

import (
	"fmt"

	"github.com/yourname/go-create-service/internal/config"
)

// Layout maps each architectural role to a directory for a given template.
type Layout struct {
	Main       string
	Config     string
	Constants  string
	Server     string
	DB         string
	Repo       string
	Cache      string
	Redis      string
	Core       string
	Domain     string
	Router     string // HTTP router + Handler interface + RegisterHandler
	Rest       string // REST handler for the hello example
	Dto        string
	Middleware string
	Lifecycle  string
	Breaker    string
	// Derived from Router.
	GraphQL string
	WS      string
	SOAP    string
	GRPC    string
}

func layoutFor(name, kind string) (Layout, error) {
	var l Layout
	switch kind {
	case config.LayoutCustom:
		l = Layout{
			Main: "main.go", Config: "config", Constants: "constants", Server: "server",
			DB: "db", Repo: "repository", Cache: "cache", Redis: "external/redis",
			Core: "core", Domain: "model", Router: "handler", Rest: "handler/hello",
			Dto: "handler/dto", Middleware: "handler/middleware",
			Lifecycle: "lifecycle", Breaker: "breaker",
		}
	case config.LayoutStandard:
		l = Layout{
			Main: "cmd/" + name + "/main.go", Config: "internal/config", Constants: "internal/constants",
			Server: "internal/server", DB: "internal/db", Repo: "internal/repository",
			Cache: "internal/cache", Redis: "internal/redis", Core: "internal/service",
			Domain: "internal/model", Router: "internal/transport", Rest: "internal/transport/hello",
			Dto: "internal/transport/dto", Middleware: "internal/transport/middleware",
			Lifecycle: "internal/lifecycle", Breaker: "internal/breaker",
		}
	case config.LayoutClean:
		l = Layout{
			Main: "main.go", Config: "infrastructure/config", Constants: "domain/constants",
			Server: "infrastructure/server", DB: "infrastructure/db", Repo: "repository",
			Cache: "infrastructure/cache", Redis: "infrastructure/redis", Core: "usecase",
			Domain: "domain", Router: "adapter", Rest: "adapter/hello",
			Dto: "adapter/dto", Middleware: "adapter/middleware",
			Lifecycle: "infrastructure/lifecycle", Breaker: "infrastructure/breaker",
		}
	case config.LayoutFeatureBased:
		l = Layout{
			Main: "cmd/" + name + "/main.go", Config: "internal/shared/config", Constants: "internal/shared/constants",
			Server: "internal/shared/server", DB: "internal/shared/db", Repo: "internal/hello/infra",
			Cache: "internal/shared/cache", Redis: "internal/shared/redis", Core: "internal/hello/app",
			Domain: "internal/hello/domain", Router: "internal/shared/transport", Rest: "internal/hello/transport",
			Dto: "internal/shared/transport/dto", Middleware: "internal/shared/transport/middleware",
			Lifecycle: "internal/shared/lifecycle", Breaker: "internal/shared/breaker",
		}
	default:
		return l, fmt.Errorf("unknown layout %q", kind)
	}
	l.GraphQL = l.Router + "/graphqlapi"
	l.WS = l.Router + "/wsapi"
	l.SOAP = l.Router + "/soapapi"
	l.GRPC = l.Router + "/grpcapi"
	return l, nil
}
