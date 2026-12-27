package generator

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/template"

	"github.com/dwi-mahardika05/go-create-service/internal/config"
)

// metaFile records how a single-service project was generated, so `go-create-service -m`
// can follow the same layout, framework and database. Projects created before this file
// existed are detected from their directory structure instead (see detectMeta).
const metaFile = ".go-create-service.json"

type projectMeta struct {
	Generator  string   `json:"generator"`
	Concept    string   `json:"concept"`
	Name       string   `json:"name"`
	Layout     string   `json:"layout"`
	Framework  string   `json:"framework"`
	Transports []string `json:"transports"`
	Database   string   `json:"database"`
	Redis      bool     `json:"redis"`
}

func (m projectMeta) has(transport string) bool {
	for _, t := range m.Transports {
		if t == transport {
			return true
		}
	}
	return false
}

func metaFor(o config.Options) projectMeta {
	return projectMeta{
		Generator:  "go-create-service",
		Concept:    o.Concept,
		Name:       o.Name,
		Layout:     o.Layout,
		Framework:  o.Framework,
		Transports: o.Transports,
		Database:   o.Database,
		Redis:      o.Redis,
	}
}

func writeMeta(root string, m projectMeta) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, metaFile), append(b, '\n'), 0o644)
}

// builtinTables are created by the init migration; a module must not reuse their names.
var builtinTables = map[string]bool{
	"users": true, "roles": true, "permissions": true, "role_permissions": true,
	"user_roles": true, "refresh_tokens": true, "oauth_providers": true,
	"user_identities": true, "audit_logs": true,
}

// ModuleLayout maps the parts of a module to directories for the layout of the project.
// Files are named after the module (<dir>/<module>.go).
type ModuleLayout struct {
	Constants string // shared errors (consts.ErrNoData)
	Dto       string // shared REST response envelope
	Domain    string // model
	Core      string // business logic
	Repo      string // storage
	Handler   string // REST handler
	Router    string // package that defines Router and Handler
	DB        string // database directory, holds migrations/
	// Embedded is true when the handler lives in the Router package itself, so it can use
	// Router directly instead of importing it.
	Embedded bool
}

func moduleLayout(layout, name string) (ModuleLayout, error) {
	l, err := layoutFor("app", layout)
	if err != nil {
		return ModuleLayout{}, err
	}
	ml := ModuleLayout{
		Constants: l.Constants, Dto: l.Dto, Domain: l.Domain, Core: l.Core, Repo: l.Repo,
		Handler: l.Router, Router: l.Router, DB: l.DB, Embedded: true,
	}
	if layout == config.LayoutFeatureBased {
		// Each module is a feature of its own: internal/<module>/{domain,app,infra,transport}.
		f := "internal/" + name
		ml.Domain, ml.Core, ml.Repo, ml.Handler = f+"/domain", f+"/app", f+"/infra", f+"/transport"
		ml.Embedded = false
	}
	return ml, nil
}

// ModuleData is the value module templates are executed with.
type ModuleData struct {
	Name       string // order_item
	Camel      string // OrderItem
	Lower      string // orderItem
	Table      string // order_items (table or collection)
	Route      string // order-items (URL segment)
	ModulePath string
	DB         string // "", postgres, mysql or mongodb
	DBName     string
	Framework  string
	L          ModuleLayout
}

func (m ModuleData) funcs() template.FuncMap {
	return template.FuncMap{
		"imp": func(dir string) string { return m.ModulePath + "/" + dir },
		"pkg": path.Base,
		// ph is the n-th query placeholder: $n for PostgreSQL, ? for MySQL.
		"ph": func(n int) string {
			if m.DB == config.DBPostgres {
				return "$" + strconv.Itoa(n)
			}
			return "?"
		},
	}
}

func camel(s string) string {
	var b strings.Builder
	for _, p := range strings.Split(s, "_") {
		if p != "" {
			b.WriteString(strings.ToUpper(p[:1]) + p[1:])
		}
	}
	return b.String()
}

// lowerCamel lowercases the first letter. Module names start with a letter (validated).
func lowerCamel(s string) string {
	c := camel(s)
	return strings.ToLower(c[:1]) + c[1:]
}

// plural gives a table name in the style of the built-in ones (users, roles, ...).
func plural(s string) string {
	if n := len(s); n > 1 && s[n-1] == 'y' {
		if prev := s[n-2]; prev >= 'a' && prev <= 'z' && !strings.ContainsRune("aeiou", rune(prev)) {
			return s[:n-1] + "ies"
		}
	}
	for _, suf := range []string{"s", "x", "z", "ch", "sh"} {
		if strings.HasSuffix(s, suf) {
			return s + "es"
		}
	}
	return s + "s"
}

// RunModule adds a module (model, core, repository and, with a REST transport, a handler)
// to the single-service project that contains startDir.
func RunModule(startDir, name string) error {
	// Go file names, identifiers and table names use "_"; the REST route turns it back into "-".
	name = strings.ReplaceAll(name, "-", "_")
	if err := config.ValidModuleName(name); err != nil {
		return err
	}
	root, err := findProjectRoot(startDir)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, "go.work")); err == nil {
		return errors.New("-m is only for single-service projects; this is a microservice workspace (go.work)")
	}
	meta, err := loadMeta(root)
	if err != nil {
		return err
	}
	if meta.Concept != config.ConceptSingle {
		return errors.New("-m is only for single-service projects")
	}
	modPath, err := readModulePath(root)
	if err != nil {
		return err
	}
	ml, err := moduleLayout(meta.Layout, name)
	if err != nil {
		return err
	}

	d := ModuleData{
		Name: name, Camel: camel(name), Lower: lowerCamel(name),
		Table: plural(name), ModulePath: modPath, Framework: meta.Framework, L: ml,
		DBName: strings.ReplaceAll(meta.Name, "-", "_"),
	}
	d.Route = strings.ReplaceAll(d.Table, "_", "-")
	if meta.Database != config.DBNone {
		d.DB = meta.Database
	}
	if d.DB != "" && builtinTables[d.Table] {
		return fmt.Errorf("module %q would use the table %q, which the init migration already creates; choose another name", name, d.Table)
	}
	if meta.Layout == config.LayoutFeatureBased {
		if _, err := os.Stat(filepath.Join(root, "internal", name)); err == nil {
			return fmt.Errorf("internal/%s already exists; choose another module name", name)
		}
	}

	plan, err := modulePlan(root, d, meta)
	if err != nil {
		return err
	}
	var clash []string
	for _, e := range plan {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(e.dest))); err == nil {
			clash = append(clash, e.dest)
		}
	}
	if len(clash) > 0 {
		return fmt.Errorf("module %q would overwrite existing files, nothing was written:\n  %s", name, strings.Join(clash, "\n  "))
	}

	// Render everything first so a template error leaves the project untouched.
	type file struct {
		dest string
		out  []byte
	}
	var files []file
	for _, e := range plan {
		out, err := renderTemplate(e.tmpl, d, d.funcs())
		if err != nil {
			return err
		}
		files = append(files, file{e.dest, formatIfGo(e.dest, out)})
	}
	for _, f := range files {
		full := filepath.Join(root, filepath.FromSlash(f.dest))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, f.out, 0o644); err != nil {
			return err
		}
	}

	printModuleNext(root, d, meta, plan)
	return nil
}

func modulePlan(root string, d ModuleData, meta projectMeta) ([]entry, error) {
	L, n := d.L, d.Name
	p := []entry{
		{"module/model.go.tmpl", L.Domain + "/" + n + ".go"},
		{"module/core.go.tmpl", L.Core + "/" + n + ".go"},
	}
	repo := "module/repository_memory.go.tmpl"
	switch d.DB {
	case config.DBPostgres, config.DBMySQL:
		repo = "module/repository_sql.go.tmpl"
	case config.DBMongo:
		repo = "module/repository_mongodb.go.tmpl"
	}
	p = append(p, entry{repo, L.Repo + "/" + n + ".go"})

	if meta.has(config.TransportREST) {
		handler := "module/handler_nethttp.go.tmpl"
		switch meta.Framework {
		case "gin":
			handler = "module/handler_gin.go.tmpl"
		case "echo":
			handler = "module/handler_echo.go.tmpl"
		case "fiber":
			handler = "module/handler_fiber.go.tmpl"
		}
		p = append(p, entry{handler, L.Handler + "/" + n + ".go"})
	}

	if d.DB != "" {
		next, err := nextMigration(filepath.Join(root, filepath.FromSlash(L.DB), "migrations"))
		if err != nil {
			return nil, err
		}
		ext, kind := "sql", d.DB
		if d.DB == config.DBMongo {
			ext = "js"
		}
		p = append(p, entry{
			"module/migration_" + kind + "." + ext + ".tmpl",
			fmt.Sprintf("%s/migrations/%05d_create_%s.%s", L.DB, next, d.Table, ext),
		})
	}
	return p, nil
}

// nextMigration returns the number after the highest numeric prefix in dir (goose and the
// mongo init scripts both order by it). A missing directory starts at 1.
func nextMigration(dir string) (int, error) {
	ents, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return 1, nil
	}
	if err != nil {
		return 0, err
	}
	highest := 0
	for _, e := range ents {
		name := e.Name()
		i := 0
		for i < len(name) && name[i] >= '0' && name[i] <= '9' {
			i++
		}
		if i == 0 {
			continue
		}
		if v, err := strconv.Atoi(name[:i]); err == nil && v > highest {
			highest = v
		}
	}
	return highest + 1, nil
}

func findProjectRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found: run this inside a project created by go-create-service")
		}
		dir = parent
	}
}

func readModulePath(root string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`), nil
		}
	}
	return "", errors.New("go.mod has no module line")
}

func loadMeta(root string) (projectMeta, error) {
	b, err := os.ReadFile(filepath.Join(root, metaFile))
	if errors.Is(err, os.ErrNotExist) {
		return detectMeta(root)
	}
	if err != nil {
		return projectMeta{}, err
	}
	var m projectMeta
	if err := json.Unmarshal(b, &m); err != nil {
		return projectMeta{}, fmt.Errorf("%s: %w", metaFile, err)
	}
	if _, err := layoutFor("app", m.Layout); err != nil {
		return projectMeta{}, fmt.Errorf("%s: %w", metaFile, err)
	}
	return m, nil
}

// detectMeta works out the layout, framework, transports and database of a project that has
// no metadata file by looking at the files the generator creates.
func detectMeta(root string) (projectMeta, error) {
	exists := func(rel string) bool {
		_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		return err == nil
	}
	read := func(rel string) string {
		b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		return string(b)
	}
	m := projectMeta{Generator: "go-create-service", Concept: config.ConceptSingle, Database: config.DBNone}
	switch {
	case exists("internal/shared/config"):
		m.Layout = config.LayoutFeatureBased
	case exists("usecase") && exists("adapter") && exists("domain"):
		m.Layout = config.LayoutClean
	case exists("internal/service") && exists("internal/transport"):
		m.Layout = config.LayoutStandard
	case exists("core") && exists("handler") && exists("model"):
		m.Layout = config.LayoutCustom
	default:
		return m, errors.New("this directory is not a single-service project created by go-create-service " +
			"(no " + metaFile + " and no known layout found); run -m from the project root")
	}
	l, err := layoutFor("app", m.Layout)
	if err != nil {
		return m, err
	}
	if exists(l.Dto + "/response.go") {
		m.Transports = append(m.Transports, config.TransportREST)
	}
	if exists(l.GraphQL + "/handler.go") {
		m.Transports = append(m.Transports, config.TransportGraphQL)
	}
	if exists(l.WS + "/handler.go") {
		m.Transports = append(m.Transports, config.TransportWebSocket)
	}
	if exists(l.SOAP + "/handler.go") {
		m.Transports = append(m.Transports, config.TransportSOAP)
	}
	if exists(l.GRPC + "/service.go") {
		m.Transports = append(m.Transports, config.TransportGRPC)
	}
	router := read(l.Router + "/router.go")
	switch {
	case router == "":
	case strings.Contains(router, "go-chi/chi"):
		m.Framework = "chi"
	case strings.Contains(router, "gin-gonic/gin"):
		m.Framework = "gin"
	case strings.Contains(router, "labstack/echo"):
		m.Framework = "echo"
	case strings.Contains(router, "gofiber/fiber"):
		m.Framework = "fiber"
	default:
		m.Framework = "stdlib"
	}
	switch dbgo := read(l.DB + "/db.go"); {
	case strings.Contains(dbgo, "jackc/pgx"):
		m.Database = config.DBPostgres
	case strings.Contains(dbgo, "go-sql-driver/mysql"):
		m.Database = config.DBMySQL
	case strings.Contains(dbgo, "mongo-driver"):
		m.Database = config.DBMongo
	}
	m.Redis = exists(l.Redis + "/redis.go")
	m.Name = envValue(read(".env.example"), "APP_NAME")
	if m.Name == "" {
		m.Name = filepath.Base(root)
	}
	return m, nil
}

func envValue(env, key string) string {
	for _, line := range strings.Split(env, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), key+"="); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func printModuleNext(root string, d ModuleData, meta projectMeta, plan []entry) {
	fmt.Printf("\n✔ module %q created in %s\n\n", d.Name, root)
	dests := make([]string, 0, len(plan))
	for _, e := range plan {
		dests = append(dests, e.dest)
	}
	sort.Strings(dests)
	for _, dest := range dests {
		fmt.Println("  +", dest)
	}

	L := d.L
	lc := d.Lower
	rest := meta.has(config.TransportREST)

	fmt.Printf("\nWire it in %s/server.go:\n\n", layoutServerDir(meta.Layout))
	fmt.Println("  import (")
	fmt.Printf("      %sCore \"%s\"\n", lc, d.ModulePath+"/"+L.Core)
	fmt.Printf("      %sRepo \"%s\"\n", lc, d.ModulePath+"/"+L.Repo)
	if rest {
		fmt.Printf("      %sHTTP \"%s\"\n", lc, d.ModulePath+"/"+L.Handler)
	}
	fmt.Println("  )")
	fmt.Println()
	switch {
	case d.DB != "":
		fmt.Printf("  %sStore := %sRepo.New%sRepository(rw.Reader, rw.Writer)\n", lc, lc, d.Camel)
	default:
		fmt.Printf("  %sStore := %sRepo.New%sRepository()\n", lc, lc, d.Camel)
	}
	fmt.Printf("  %sService := %sCore.New%sService(%sStore)\n", lc, lc, d.Camel, lc)
	if rest {
		fmt.Printf("  handlers = append(handlers, %sHTTP.New%sHandler(%sService))\n", lc, d.Camel, lc)
		fmt.Printf("\nRoutes: GET/POST /api/v1/%s, GET/PUT/DELETE /api/v1/%s/{id}\n", d.Route, d.Route)
	} else {
		fmt.Println("\nNo REST transport in this project, so no HTTP handler was generated.")
	}

	if d.DB != "" {
		fmt.Println("\nApply the new table:")
		if d.DB == config.DBMongo {
			fmt.Println("  make migrate-up   # or restart the mongo container on an empty volume")
		} else {
			fmt.Println("  make migrate-up")
		}
	}
	fmt.Println()
}

func layoutServerDir(layout string) string {
	l, err := layoutFor("app", layout)
	if err != nil {
		return "server"
	}
	return l.Server
}
