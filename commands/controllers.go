package commands

import (
	"context"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

var (
	controllerSlug  = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	controllerTable = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

// MakeController writes the skeleton of a model and a controller for a table, already
// registered, so the BREAD editor offers them.
type MakeController struct {
	table, to string
}

func (*MakeController) Name() string { return "make:controller" }
func (*MakeController) Description() string {
	return "Create a model and a controller a LEAD can be tied to"
}

func (*MakeController) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "SLUG", Description: "The LEAD's address after /b/, such as clients", Required: true}}
}

func (c *MakeController) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.table, "table", "", "The model's `table` (defaults to the slug, with underscores)")
	flags.StringVar(&c.to, "to", "custom", "The folder the file is written to")
}

func (c *MakeController) Run(ctx context.Context, out *console.Console) error {
	slug := out.Args[0]
	if !controllerSlug.MatchString(slug) {
		return console.Usagef("`%s` no es una dirección válida: usa minúsculas, números, guiones y guiones bajos, empezando por una letra", slug)
	}

	file := strings.ReplaceAll(slug, "-", "_")
	table := c.table
	if table == "" {
		table = file
	}
	if !controllerTable.MatchString(table) {
		return console.Usagef("`%s` no es un nombre de tabla válido", table)
	}

	path := filepath.Join(c.to, file+".go")
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("ya existe %s: no se sobrescribe; bórralo primero si quieres empezar de nuevo", filepath.ToSlash(path))
	}

	source, err := format.Source([]byte(controllerSkeleton(studly(slug), table)))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(c.to, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, source, 0o644); err != nil {
		return err
	}

	out.Stepf("%s", filepath.ToSlash(path))
	out.Linef("Recompila, y en el editor del LEAD elige el modelo «%s» y el controlador «%sController».", studly(slug), studly(slug))

	return nil
}

// studly turns clients or client-types into Clients or ClientTypes.
func studly(slug string) string {
	var name strings.Builder
	for _, word := range strings.FieldsFunc(slug, func(r rune) bool { return r == '-' || r == '_' }) {
		name.WriteString(strings.ToUpper(word[:1]) + word[1:])
	}

	return name.String()
}

func controllerSkeleton(name, table string) string {
	return fmt.Sprintf(`package custom

import (
	"go.laravel.com/web"

	"zemperlead/bread"
)

// The model and the controller of the %[2]s table. Pick them in the BREAD editor; what is left out
// is the generic behavior.
func init() {
	bread.RegisterModel(bread.Model{
		Name:  "%[1]s",
		Table: "%[2]s",
		// Hooks, all optional: Scope, Rules, Saving and Saved.
	})

	bread.RegisterController(bread.Controller{
		Name: "%[1]sController",
		// Declare only the actions you change: Index, Show, Create, Store, Edit, Update and Destroy.
		// Each runs after the role has been checked; call generic(r) to do what the screen does.
		Index: func(r *web.Request, spec bread.Spec, generic bread.Handler) *web.Response {
			return generic(r)
		},
	})
}
`, name, table)
}
