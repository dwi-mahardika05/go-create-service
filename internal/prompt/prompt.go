// Package prompt asks the developer for any option not given as a flag.
// promptui drives single-choice menus, survey drives text input, confirmations
// and the transport multi-select.
package prompt

import (
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/manifoldco/promptui"

	"github.com/yourname/go-create-service/internal/config"
)

type choice struct{ Value, Desc string }

func selectOne(label string, items []choice, def string) (string, error) {
	pos := 0
	for i, it := range items {
		if it.Value == def {
			pos = i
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
		err = survey.AskOne(&survey.Input{
			Message: "Service name:",
			Help:    "Lowercase letters, digits and _ only. Spaces are converted to _.",
		}, &o.Name,
			survey.WithValidator(func(v interface{}) error {
				s, _ := v.(string)
				if !config.ValidName(config.NormalizeName(s)) {
					return fmt.Errorf("use lowercase letters, digits and _ (no hyphens), starting with a letter")
				}
				return nil
			}))
		if err != nil {
			return err
		}
		o.Name = config.NormalizeName(o.Name)
	}

	if !provided["out"] {
		err = survey.AskOne(&survey.Input{
			Message: "Output directory (a folder named after the service is created inside):",
			Default: ".",
			Help:    "Example: . or ~/projects or /srv/apps",
		}, &o.OutDir)
		if err != nil {
			return err
		}
	}

	if !provided["use-git"] {
		err = survey.AskOne(&survey.Confirm{Message: "Use Git?", Default: true}, &o.UseGit)
		if err != nil {
			return err
		}
	}

	if !provided["repo"] {
		err = survey.AskOne(&survey.Input{
			Message: "Git repository (no http:// or https://, empty = use service name as module):",
			Help:    "Example: github.com/acme/orders. The last segment must use only lowercase letters, digits and _.",
		}, &o.Repo, survey.WithValidator(func(v interface{}) error {
			s, _ := v.(string)
			return config.ValidRepo(s)
		}))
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
			err = survey.AskOne(&survey.MultiSelect{
				Message: "Transport (space to toggle, enter to confirm):",
				Options: config.Transports,
				Default: []string{config.TransportREST},
			}, &o.Transports, survey.WithValidator(survey.MinItems(1)))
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
		err = survey.AskOne(&survey.Confirm{Message: "Use Redis cache?", Default: false}, &o.Redis)
		if err != nil {
			return err
		}
	}
	return nil
}
