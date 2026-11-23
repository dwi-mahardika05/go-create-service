// Package generator renders the embedded templates into a new project.
package generator

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"text/template"

	"golang.org/x/crypto/bcrypt"

	"github.com/yourname/go-create-service/internal/config"
)

//go:embed all:templates
var tplFS embed.FS

// Data is the value every template is executed with.
type Data struct {
	config.Options
	ModulePath string
	L          Layout
	MainPkg    string // argument for `go run` / `go build`
	DB         string // "" when no database
	DBName     string
	HTTP       bool
	REST       bool
	GRPC       bool
	GraphQL    bool
	WebSocket  bool
	SOAP       bool
	ProtoPkg   string
	GoVersion  string
	// Pkg is the Go package name of the file being rendered (its directory name).
	Pkg string
	// AdminPasswordHash is a fresh bcrypt hash of the default admin password, used by seed migrations.
	AdminPasswordHash string
}

// DefaultAdminPassword is the password of the seeded admin account. It must be changed at first login.
const DefaultAdminPassword = "admin"

// GoVersion is written to go.mod, go.work and the Dockerfile of generated projects.
const GoVersion = "1.26.11"

type entry struct{ tmpl, dest string }

func newData(o config.Options) (Data, error) {
	d := Data{
		Options:    o,
		ModulePath: o.Module(),
		HTTP:       o.NeedsHTTP(),
		REST:       o.Has(config.TransportREST),
		GRPC:       o.Has(config.TransportGRPC),
		GraphQL:    o.Has(config.TransportGraphQL),
		WebSocket:  o.Has(config.TransportWebSocket),
		SOAP:       o.Has(config.TransportSOAP),
		DBName:     strings.NewReplacer("-", "_").Replace(o.Name),
		ProtoPkg:   strings.NewReplacer("-", "_").Replace(o.Name),
		GoVersion:  GoVersion,
	}
	if o.Database != config.DBNone {
		d.DB = o.Database
	}
	if d.DB != "" {
		h, err := bcrypt.GenerateFromPassword([]byte(DefaultAdminPassword), 12)
		if err != nil {
			return d, err
		}
		d.AdminPasswordHash = string(h)
	}
	if o.Concept == config.ConceptSingle {
		l, err := layoutFor(o.Name, o.Layout)
		if err != nil {
			return d, err
		}
		d.L = l
		d.MainPkg = "."
		if strings.HasPrefix(l.Main, "cmd/") {
			d.MainPkg = "./" + path.Dir(l.Main)
		}
	}
	return d, nil
}

func (d Data) funcs() template.FuncMap {
	return template.FuncMap{
		"imp": func(dir string) string { return d.ModulePath + "/" + dir },
		"pkg": func(dir string) string { return path.Base(dir) },
	}
}

func (d Data) render(tmplPath string) ([]byte, error) {
	return renderTemplate(tmplPath, d, d.funcs())
}

// renderTemplate executes the embedded template tmplPath with data.
func renderTemplate(tmplPath string, data any, funcs template.FuncMap) ([]byte, error) {
	raw, err := tplFS.ReadFile("templates/" + tmplPath)
	if err != nil {
		return nil, err
	}
	t, err := template.New(tmplPath).Funcs(funcs).Option("missingkey=error").Parse(string(raw))
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", tmplPath, err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("execute %s: %w", tmplPath, err)
	}
	return buf.Bytes(), nil
}

// formatIfGo runs go/format on generated Go files. A syntax error means a template bug, so it is
// reported as a warning naming the file and the unformatted output is still written.
func formatIfGo(dest string, out []byte) []byte {
	if !strings.HasSuffix(dest, ".go") {
		return out
	}
	formatted, err := format.Source(out)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: %s is not valid Go (template bug?): %v\n", dest, err)
		return out
	}
	return formatted
}

// Run generates the project described by o.
func Run(o config.Options, tidy bool) error {
	d, err := newData(o)
	if err != nil {
		return err
	}
	proj := o.ProjectDir()
	if st, err := os.Stat(proj); err == nil && st.IsDir() {
		if ents, _ := os.ReadDir(proj); len(ents) > 0 {
			return fmt.Errorf("output directory %q already exists and is not empty", proj)
		}
	}

	var plan []entry
	if o.Concept == config.ConceptMicroservice {
		plan = microPlan(d)
	} else {
		plan = singlePlan(d)
	}

	for _, e := range plan {
		d.Pkg = path.Base(path.Dir(e.dest))
		out, err := d.render(e.tmpl)
		if err != nil {
			return err
		}
		out = formatIfGo(e.dest, out)
		full := filepath.Join(proj, filepath.FromSlash(e.dest))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, out, 0o644); err != nil {
			return err
		}
	}

	if o.Concept == config.ConceptSingle {
		if err := writeMeta(proj, metaFor(o)); err != nil {
			return err
		}
	}

	if o.UseGit {
		gitInit(o, proj)
	}
	needsProto := d.GRPC || o.Concept == config.ConceptMicroservice
	if tidy && !needsProto {
		runIn(proj, "go", "mod", "tidy")
	}
	printNext(o, proj, needsProto)
	return nil
}

func runIn(dir string, name string, args ...string) {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: `%s %s` failed: %v\n", name, strings.Join(args, " "), err)
	}
}

func gitInit(o config.Options, proj string) {
	if _, err := exec.LookPath("git"); err != nil {
		fmt.Fprintln(os.Stderr, "warning: git not found, skipping git init")
		return
	}
	runIn(proj, "git", "init", "-q")
	if o.Repo != "" {
		runIn(proj, "git", "remote", "add", "origin", "https://"+o.Repo+".git")
	}
}

func printNext(o config.Options, proj string, needsProto bool) {
	fmt.Printf("\n✔ %s project %q created in %s\n\nNext steps:\n  cd %s\n", o.Concept, o.Name, proj, proj)
	if needsProto {
		fmt.Println("  make setup      # installs protoc plugins, generates gRPC code, runs go mod tidy")
		fmt.Println("                  # (requires protoc: https://grpc.io/docs/protoc-installation/)")
	}
	fmt.Println("  cp .env.example .env")
	if o.Database != config.DBNone || o.Redis {
		fmt.Println("  docker compose up -d")
	}
	fmt.Println("  make run")
	if o.Concept == config.ConceptSingle {
		fmt.Println("\nAdd a module later (model, core, handler, repository) from inside the project:")
		fmt.Println("  go-create-service -m <module_name>")
	}
}
