// Package config holds the generator options and their validation.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const (
	ConceptSingle       = "single"
	ConceptMicroservice = "microservice"

	LayoutCustom       = "custom"
	LayoutStandard     = "standard"
	LayoutClean        = "clean"
	LayoutFeatureBased = "feature-based"

	TransportREST      = "rest"
	TransportGRPC      = "grpc"
	TransportGraphQL   = "graphql"
	TransportWebSocket = "websocket"
	TransportSOAP      = "soap"

	DBNone     = "none"
	DBPostgres = "postgres"
	DBMySQL    = "mysql"
	DBMongo    = "mongodb"
)

var (
	Concepts   = []string{ConceptSingle, ConceptMicroservice}
	Layouts    = []string{LayoutCustom, LayoutStandard, LayoutClean, LayoutFeatureBased}
	Transports = []string{TransportREST, TransportGRPC, TransportGraphQL, TransportWebSocket, TransportSOAP}
	Frameworks = []string{"chi", "stdlib", "gin", "echo", "fiber"}
	Databases  = []string{DBNone, DBPostgres, DBMySQL, DBMongo}
)

var nameRe = regexp.MustCompile(`^[a-z]([a-z0-9_-]*[a-z0-9_])?$`)

// ValidName reports whether s is an acceptable service name: lowercase letters, digits, "_"
// and "-", starting with a letter and not ending with "-". Database and proto names, which
// cannot contain "-", get "_" instead.
func ValidName(s string) bool { return nameRe.MatchString(s) }

// NormalizeName lowercases s and turns whitespace runs into a single underscore.
func NormalizeName(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), "_"))
}

var moduleRe = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

// goFileSuffixes are the last "_" segments that make the Go tool treat a file specially
// (name_test.go, name_linux.go, name_arm64.go, ...). A module named like that would generate
// files that are skipped or only built on some platforms.
var goFileSuffixes = map[string]bool{
	"test": true,
	// GOOS
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true, "hurd": true,
	"illumos": true, "ios": true, "js": true, "linux": true, "nacl": true, "netbsd": true,
	"openbsd": true, "plan9": true, "solaris": true, "wasip1": true, "windows": true, "zos": true,
	// GOARCH
	"386": true, "amd64": true, "amd64p32": true, "arm": true, "armbe": true, "arm64": true,
	"arm64be": true, "loong64": true, "mips": true, "mipsle": true, "mips64": true, "mips64le": true,
	"mips64p32": true, "mips64p32le": true, "ppc": true, "ppc64": true, "ppc64le": true,
	"riscv": true, "riscv64": true, "s390": true, "s390x": true, "sparc": true, "sparc64": true, "wasm": true,
}

// reservedModuleNames would collide with types and helpers of the built-in user module (User,
// Role, Principal, Identity, RefreshToken, AuditEntry and the token/provider/audit/permission
// storage types), so a generated module cannot use them.
var reservedModuleNames = map[string]bool{
	"user": true, "role": true, "principal": true, "identity": true, "refresh_token": true,
	"audit_entry": true, "token": true, "provider": true, "audit": true, "permission": true,
}

// MaxModuleNameLen keeps generated table and index names inside database identifier limits.
const MaxModuleNameLen = 40

// ValidModuleName checks a module name given with -m. It is deliberately strict and does not
// normalize anything: spaces are rejected (never converted), only lowercase letters, digits and
// single "_" separators are accepted, and the name must start with a letter.
func ValidModuleName(s string) error {
	switch {
	case s == "":
		return fmt.Errorf("module name is required, for example: go-create-service -m order_item")
	case strings.ContainsAny(s, " \t\r\n"):
		return fmt.Errorf("module name %q must not contain spaces; use _ instead (for example order_item)", s)
	case strings.Contains(s, "-"):
		return fmt.Errorf("module name %q must not contain hyphens; use _ instead (for example order_item)", s)
	case len(s) > MaxModuleNameLen:
		return fmt.Errorf("module name is too long (%d characters, maximum %d)", len(s), MaxModuleNameLen)
	case !moduleRe.MatchString(s):
		return fmt.Errorf("module name %q is invalid: use lowercase letters, digits and single _ separators, starting with a letter (for example order_item)", s)
	}
	if reservedModuleNames[s] {
		return fmt.Errorf("module name %q is taken by the built-in user module (accounts, roles, sessions); choose another name", s)
	}
	if i := strings.LastIndex(s, "_"); i >= 0 && goFileSuffixes[s[i+1:]] {
		return fmt.Errorf("module name %q must not end in _%s: the Go tool treats files named *_%s.go specially", s, s[i+1:], s[i+1:])
	}
	return nil
}

// ValidRepo checks a repository path (without scheme). The last segment is the
// module name and follows the same rule as service names; host and owner
// segments are controlled by the Git host, so they are only checked for spaces.
func ValidRepo(s string) error {
	s = NormalizeRepo(s)
	if s == "" {
		return nil
	}
	if strings.ContainsAny(s, " \t") {
		return fmt.Errorf("repository path must not contain spaces; use _ instead")
	}
	segs := strings.Split(s, "/")
	if last := segs[len(segs)-1]; !nameRe.MatchString(last) {
		return fmt.Errorf("last segment %q of the repository path must use only lowercase letters, digits, _ and -, starting with a letter", last)
	}
	return nil
}

// Options is everything the generator needs to know.
type Options struct {
	Concept    string
	Name       string
	Repo       string // e.g. github.com/acme/orders (no scheme)
	UseGit     bool
	Layout     string
	Transports []string
	Framework  string
	Database   string
	Redis      bool
	OutDir     string // parent directory; the project is created in OutDir/Name
	KitPath    string // optional local checkout of go-paw-kit, added as a replace directive
}

var msysDrive = regexp.MustCompile(`^/([a-zA-Z])(/|$)`)

// NativePath turns a Git Bash path such as /d/work into D:/work on Windows. Git Bash converts
// command line arguments by itself, but not text typed at a prompt.
func NativePath(p string) string {
	if runtime.GOOS != "windows" {
		return p
	}
	if m := msysDrive.FindStringSubmatch(p); m != nil {
		return strings.ToUpper(m[1]) + ":/" + p[len(m[0]):]
	}
	return p
}

// ProjectDir is the directory the project is generated into.
func (o Options) ProjectDir() string { return filepath.Join(o.OutDir, o.Name) }

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func (o Options) Has(transport string) bool { return contains(o.Transports, transport) }

// NeedsHTTP reports whether any selected transport runs on an HTTP server.
func (o Options) NeedsHTTP() bool {
	return o.Has(TransportREST) || o.Has(TransportGraphQL) || o.Has(TransportWebSocket) || o.Has(TransportSOAP)
}

// NormalizeRepo strips http(s):// and a trailing .git or slash.
func NormalizeRepo(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimSuffix(s, "/")
	s = strings.TrimSuffix(s, ".git")
	return s
}

// Module returns the Go module path.
func (o Options) Module() string {
	if o.Repo != "" {
		return o.Repo
	}
	return o.Name
}

// Normalize fills defaults and derives dependent values.
func (o *Options) Normalize() {
	o.Name = NormalizeName(o.Name)
	o.Repo = NormalizeRepo(o.Repo)
	if o.Database == "" {
		o.Database = DBNone
	}
	o.OutDir = NativePath(strings.TrimSpace(o.OutDir))
	if o.OutDir == "" {
		o.OutDir = "."
	}
	if o.OutDir == "~" || strings.HasPrefix(o.OutDir, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			o.OutDir = filepath.Join(home, strings.TrimPrefix(o.OutDir, "~"))
		}
	}
	if o.Concept == ConceptMicroservice {
		// Services talk gRPC internally; the gateway exposes REST with chi.
		o.Transports = []string{TransportGRPC}
		o.Framework = "chi"
		o.Layout = ""
		// user_svc stores accounts, roles and sessions, so a database is required.
		if o.Database == DBNone {
			o.Database = DBPostgres
		}
		return
	}
	if o.Layout == "" {
		o.Layout = LayoutStandard
	}
	if o.NeedsHTTP() && o.Framework == "" {
		o.Framework = "chi"
	}
	if !o.NeedsHTTP() {
		o.Framework = ""
	}
}

// Validate checks the options after Normalize.
func (o Options) Validate() error {
	if !contains(Concepts, o.Concept) {
		return fmt.Errorf("concept must be one of %v", Concepts)
	}
	if !nameRe.MatchString(o.Name) {
		return fmt.Errorf("service name %q must use only lowercase letters, digits, _ and - (spaces become _), starting with a letter and not ending with -", o.Name)
	}
	if err := ValidRepo(o.Repo); err != nil {
		return err
	}
	if !contains(Databases, o.Database) {
		return fmt.Errorf("database must be one of %v", Databases)
	}
	if o.Concept == ConceptMicroservice {
		return nil
	}
	if !contains(Layouts, o.Layout) {
		return fmt.Errorf("layout must be one of %v", Layouts)
	}
	if len(o.Transports) == 0 {
		return fmt.Errorf("select at least one transport (%v)", Transports)
	}
	for _, t := range o.Transports {
		if !contains(Transports, t) {
			return fmt.Errorf("unknown transport %q (supported: %v)", t, Transports)
		}
	}
	if o.NeedsHTTP() && !contains(Frameworks, o.Framework) {
		return fmt.Errorf("http framework must be one of %v", Frameworks)
	}
	if o.Framework == "fiber" && o.Has(TransportWebSocket) {
		return fmt.Errorf("websocket transport is not supported with fiber (fasthttp cannot hijack net/http connections); choose chi, stdlib, gin or echo")
	}
	return nil
}
