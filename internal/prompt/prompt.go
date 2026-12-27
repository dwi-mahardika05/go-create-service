// Package prompt asks the developer for any option not given as a flag.
// In a real terminal promptui drives single-choice menus and survey the rest; without one
// (Git Bash/mintty, pipes) every question is a plain line prompt.
package prompt

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/manifoldco/promptui"
	"golang.org/x/term"

	"github.com/dwi-mahardika05/go-create-service/internal/config"
)

type choice struct{ Value, Desc string }

// Arrow-key menus need a real terminal. Git Bash (mintty) gives Windows programs a pipe instead
// of a console, so there we fall back to numbered prompts that only read whole lines.
var plain = !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd()))

var stdin = bufio.NewReader(os.Stdin)

// UsePlain forces the numbered prompts.
func UsePlain() { plain = true }

// readLine returns the trimmed answer. End of input is an error, so a script with missing flags
// stops instead of accepting defaults silently.
func readLine() (string, error) {
	s, err := stdin.ReadString('\n')
	if errors.Is(err, io.EOF) && s != "" {
		err = nil
	}
	if errors.Is(err, io.EOF) {
		return "", errors.New("no input: pass the remaining options as flags (see --help)")
	}
	return strings.TrimSpace(s), err
}

func input(msg, help, def string, validate func(string) error) (string, error) {
	if !plain {
		var out string
		var opts []survey.AskOpt
		if validate != nil {
			opts = append(opts, survey.WithValidator(func(v interface{}) error {
				s, _ := v.(string)
				return validate(s)
			}))
		}
		err := survey.AskOne(&survey.Input{Message: msg, Help: help, Default: def}, &out, opts...)
		return out, err
	}
	for {
		if def != "" {
			fmt.Printf("%s [%s] ", msg, def)
		} else {
			fmt.Printf("%s ", msg)
		}
		s, err := readLine()
		if err != nil {
			return "", err
		}
		if s == "" {
			s = def
		}
		if validate != nil {
			if err := validate(s); err != nil {
				fmt.Println("  ", err)
				continue
			}
		}
		return s, nil
	}
}

func confirm(msg string, def bool) (bool, error) {
	if !plain {
		out := def
		err := survey.AskOne(&survey.Confirm{Message: msg, Default: def}, &out)
		return out, err
	}
	hint := "y/N"
	if def {
		hint = "Y/n"
	}
	for {
		fmt.Printf("%s (%s) ", msg, hint)
		s, err := readLine()
		if err != nil {
			return false, err
		}
		switch strings.ToLower(s) {
		case "":
			return def, nil
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
	}
}

// pick accepts a number or the value itself.
func pick(s string, values []string) (string, bool) {
	if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= len(values) {
		return values[n-1], true
	}
	s = strings.ToLower(s)
	return s, slices.Contains(values, s)
}

func multiSelect(msg string, options, def []string) ([]string, error) {
	if !plain {
		var out []string
		err := survey.AskOne(&survey.MultiSelect{Message: msg + " (space to toggle, enter to confirm):", Options: options, Default: def},
			&out, survey.WithValidator(survey.MinItems(1)))
		return out, err
	}
	fmt.Println(msg)
	for i, o := range options {
		fmt.Printf("  %d) %s\n", i+1, o)
	}
next:
	for {
		fmt.Printf("Numbers or names, comma separated [%s]: ", strings.Join(def, ","))
		s, err := readLine()
		if err != nil {
			return nil, err
		}
		var out []string
		for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
			v, ok := pick(f, options)
			if !ok {
				fmt.Println("   unknown choice:", f)
				continue next
			}
			if !slices.Contains(out, v) {
				out = append(out, v)
			}
		}
		if len(out) == 0 {
			return def, nil
		}
		return out, nil
	}
}

func selectOne(label string, items []choice, def string) (string, error) {
	pos := 0
	values := make([]string, len(items))
	for i, it := range items {
		values[i] = it.Value
		if it.Value == def {
			pos = i
		}
	}
	if plain {
		fmt.Println(label + ":")
		for i, it := range items {
			fmt.Printf("  %d) %-14s %s\n", i+1, it.Value, it.Desc)
		}
		for {
			fmt.Printf("Choose [%s]: ", def)
			s, err := readLine()
			if err != nil {
				return "", err
			}
			if s == "" {
				return def, nil
			}
			if v, ok := pick(s, values); ok {
				return v, nil
			}
		}
	}
	p := promptui.Select{
		Label:     label,
		Items:     items,
		CursorPos: pos,
		Size:      len(items),
		Templates: &promptui.SelectTemplates{
			Label:    "{{ . }}",
			Active:   "▸ {{ .Value | cyan }}",
			Inactive: "  {{ .Value }}",
			Selected: "✔ " + label + ": {{ .Value | green }}",
			Details:  "{{ .Desc | faint }}",
		},
	}
	i, _, err := p.Run()
	if err != nil {
		return "", err
	}
	return items[i].Value, nil
}

// Fill prompts for every option whose flag name is not in provided.
func Fill(o *config.Options, provided map[string]bool) error {
	var err error

	if !provided["concept"] {
		o.Concept, err = selectOne("Concept", []choice{
			{config.ConceptSingle, "One backend service with one or more transports"},
			{config.ConceptMicroservice, "gateway + hello-svc + user-svc, gRPC internally, go.work"},
		}, config.ConceptSingle)
		if err != nil {
			return err
		}
	}

	if !provided["name"] {
		o.Name, err = input("Service name:", "Lowercase letters, digits, _ and -. Spaces are converted to _.", "", func(s string) error {
			if !config.ValidName(config.NormalizeName(s)) {
				return fmt.Errorf("use lowercase letters, digits, _ and -, starting with a letter and not ending with -")
			}
			return nil
		})
		if err != nil {
			return err
		}
		o.Name = config.NormalizeName(o.Name)
	}

	if !provided["out"] {
		o.OutDir, err = input("Output directory (a folder named after the service is created inside):", "Example: . or ~/projects", ".", nil)
		if err != nil {
			return err
		}
	}

	if !provided["use-git"] {
		if o.UseGit, err = confirm("Use Git?", true); err != nil {
			return err
		}
	}

	if !provided["repo"] {
		o.Repo, err = input("Git repository (no http:// or https://, empty = use service name as module):",
			"Example: gitlab.com/acme/orders. The last segment uses lowercase letters, digits, _ and -.", "", config.ValidRepo)
		if err != nil {
			return err
		}
		o.Repo = strings.TrimSpace(o.Repo)
	}

	if o.Concept == config.ConceptSingle {
		if !provided["layout"] {
			o.Layout, err = selectOne("Layout", []choice{
				{config.LayoutCustom, "handler/ core/ repository/ model/"},
				{config.LayoutStandard, "cmd/ + internal/ (go.dev/doc/modules/layout)"},
				{config.LayoutClean, "domain/ usecase/ repository/ adapter/ infrastructure/"},
				{config.LayoutFeatureBased, "internal/<feature>/{domain,app,infra,transport}"},
			}, config.LayoutStandard)
			if err != nil {
				return err
			}
		}

		if !provided["transport"] {
			o.Transports, err = multiSelect("Transport", config.Transports, []string{config.TransportREST})
			if err != nil {
				return err
			}
		}

		if o.NeedsHTTP() && !provided["framework"] {
			o.Framework, err = selectOne("HTTP framework", []choice{
				{"chi", "default, net/http compatible"},
				{"stdlib", "net/http ServeMux (Go 1.22+ patterns)"},
				{"gin", ""},
				{"echo", ""},
				{"fiber", "fasthttp based, no WebSocket transport"},
			}, "chi")
			if err != nil {
				return err
			}
		}
	}

	if !provided["db"] {
		dbs := []choice{
			{config.DBPostgres, "pgx + goose migrations (schema and seed data)"},
			{config.DBMySQL, "go-sql-driver + goose migrations (schema and seed data)"},
			{config.DBMongo, "official mongo driver, mongosh migrations"},
		}
		def := config.DBPostgres
		if o.Concept == config.ConceptSingle {
			dbs = append([]choice{{config.DBNone, "no database config or dependency"}}, dbs...)
			def = config.DBNone
		}
		o.Database, err = selectOne("Database", dbs, def)
		if err != nil {
			return err
		}
	}

	if o.Concept == config.ConceptSingle && !provided["redis"] {
		if o.Redis, err = confirm("Use Redis cache?", false); err != nil {
			return err
		}
	}
	return nil
}
