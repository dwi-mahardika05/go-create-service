package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2/terminal"
	"github.com/manifoldco/promptui"

	"github.com/dwi-mahardika05/go-create-service/internal/config"
	"github.com/dwi-mahardika05/go-create-service/internal/generator"
	"github.com/dwi-mahardika05/go-create-service/internal/prompt"
)

func main() {
	if err := run(); err != nil {
		if errors.Is(err, terminal.InterruptErr) || errors.Is(err, promptui.ErrInterrupt) {
			fmt.Fprintln(os.Stderr, "cancelled")
			os.Exit(130)
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		o         config.Options
		transport string
		tidy      bool
		module    string
		plain     bool
	)
	fs := flag.NewFlagSet("go-create-service", flag.ExitOnError)
	fs.StringVar(&o.Concept, "concept", "", "single | microservice")
	fs.StringVar(&o.Name, "name", "", "service name")
	fs.StringVar(&o.Repo, "repo", "", "repository URL without http(s)://, e.g. github.com/acme/orders")
	fs.BoolVar(&o.UseGit, "use-git", true, "run git init (and add remote when --repo is set)")
	fs.StringVar(&o.Layout, "layout", "", "custom | standard | clean | feature-based")
	fs.StringVar(&transport, "transport", "", "comma separated: rest,grpc,graphql,websocket,soap")
	fs.StringVar(&o.Framework, "framework", "", "stdlib | chi | gin | echo | fiber")
	fs.StringVar(&o.Database, "db", "", "none | postgres | mysql | mongodb")
	fs.BoolVar(&o.Redis, "redis", false, "include Redis cache")
	fs.StringVar(&o.OutDir, "out", "", "parent output directory; the project is created in <out>/<name> (default: .)")
	fs.BoolVar(&tidy, "tidy", true, "run go mod tidy when the project has no protobuf step")
	fs.BoolVar(&plain, "plain", false, "numbered text prompts instead of arrow-key menus (automatic in Git Bash/mintty)")
	fs.StringVar(&o.KitPath, "kit-path", os.Getenv("GO_PAW_KIT"), "local go-paw-kit folder, adds a replace directive (default: $GO_PAW_KIT)")
	fs.StringVar(&module, "m", "", "add a module to the current single-service project: -m order_item (lowercase letters, digits, _ or -; no spaces)")
	fs.StringVar(&module, "module", "", "same as -m")
	fs.Usage = func() {
		fmt.Fprint(os.Stderr, "go-create-service: Go backend project generator\n\n"+
			"Usage:\n"+
			"  go-create-service [flags]      create a project; any option not given as a flag is asked interactively\n"+
			"  go-create-service -m <name>    add a module (model, core, handler, repository) to the project in the\n"+
			"                                 current directory; no prompts, and no other flags are accepted\n\n")
		fs.PrintDefaults()
	}
	_ = fs.Parse(os.Args[1:])

	provided := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { provided[f.Name] = true })

	if provided["m"] || provided["module"] {
		return runModule(module, provided, fs.Args())
	}

	if transport != "" {
		o.Transports = strings.Split(strings.ReplaceAll(transport, " ", ""), ",")
	}
	// A microservice repo has fixed transport/layout/framework, so don't ask.
	if o.Concept == config.ConceptMicroservice {
		provided["layout"], provided["transport"], provided["framework"] = true, true, true
	}
	if o.Concept != "" {
		provided["concept"] = true
	}
	if o.Concept == config.ConceptMicroservice {
		provided["redis"] = true
	}
	if o.Concept == config.ConceptSingle && o.NeedsHTTP() && o.Framework != "" {
		provided["framework"] = true
	}

	if plain {
		prompt.UsePlain()
	}
	if err := prompt.Fill(&o, provided); err != nil {
		return err
	}
	before := o.Database
	o.Normalize()
	if o.Concept == config.ConceptMicroservice && (before == "" || before == config.DBNone) {
		fmt.Println("note: user_svc needs a database, using postgres (choose another with --db)")
	}
	if err := o.Validate(); err != nil {
		return err
	}
	return generator.Run(o, tidy)
}

// runModule handles `go-create-service -m <name>`. It never prompts: everything it needs comes
// from the name and from the project in the current directory.
func runModule(name string, provided map[string]bool, rest []string) error {
	for f := range provided {
		if f != "m" && f != "module" {
			return fmt.Errorf("-m cannot be combined with -%s", f)
		}
	}
	if len(rest) > 0 {
		return fmt.Errorf("unexpected argument %q after the module name; module names cannot contain spaces, use _ instead (for example: -m order_item)", strings.Join(rest, " "))
	}
	return generator.RunModule(".", name)
}
