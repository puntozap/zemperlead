package commands

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/services"
)

var (
	screenPages = []string{"Index", "Show", "Form"}
	screenSlug  = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
)

// MakeScreen copies the stock pages of a BREAD to the folder of one table, where
// they can be edited; the app uses them instead of the stock ones for that table.
type MakeScreen struct {
	only, stock, to string
}

func (*MakeScreen) Name() string { return "make:screen" }
func (*MakeScreen) Description() string {
	return "Copy the stock pages of a LEAD so a table can have its own screens"
}

func (*MakeScreen) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "SLUG", Description: "The LEAD's address after /b/, such as clients", Required: true}}
}

func (c *MakeScreen) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.only, "only", "", "Copy only these `pages`, separated by commas: Index, Show, Form (default: all)")
	flags.StringVar(&c.stock, "stock", "resources/js/records/stock", "The folder with the stock pages")
	flags.StringVar(&c.to, "to", "resources/js/pages/Custom", "The folder that holds the screens of each table")
}

func (c *MakeScreen) Run(ctx context.Context, out *console.Console) error {
	slug := out.Args[0]
	if !screenSlug.MatchString(slug) {
		return console.Usagef("`%s` no es una dirección válida: usa minúsculas, números, guiones y guiones bajos", slug)
	}

	pages, err := c.pages()
	if err != nil {
		return console.Usagef("%v", err)
	}

	if err := requireLead(ctx, slug); err != nil {
		return err
	}

	dir := filepath.Join(c.to, slug)
	var taken []string
	for _, page := range pages {
		if _, err := os.Stat(filepath.Join(dir, page+".tsx")); err == nil {
			taken = append(taken, page+".tsx")
		}
	}
	if len(taken) > 0 {
		return fmt.Errorf("ya existen %s en %s: no se sobrescribe nada; bórralos primero si quieres empezar de nuevo", strings.Join(taken, ", "), filepath.ToSlash(dir))
	}

	sources := make(map[string][]byte, len(pages))
	for _, page := range pages {
		body, err := os.ReadFile(filepath.Join(c.stock, page+".tsx"))
		if err != nil {
			return fmt.Errorf("no puedo leer la página %s de %s: %w", page, filepath.ToSlash(c.stock), err)
		}
		sources[page] = body
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, page := range pages {
		if err := os.WriteFile(filepath.Join(dir, page+".tsx"), sources[page], 0o644); err != nil {
			return err
		}
		out.Stepf("%s/%s.tsx", filepath.ToSlash(dir), page)
	}

	out.Linef("Edítalas y recompila con `npm run build` (o reinicia `npm run dev`). Las que borres vuelven a ser las de siempre.")

	return nil
}

// requireLead stops a screen being made for a slug no company has a LEAD for: its pages
// would be picked by the slug alone, so a typo would leave screens nobody ever sees.
func requireLead(ctx context.Context, slug string) error {
	companies, err := model.Query[models.Tenant]().WhereEq("active", true).OrderBy("slug").Get(ctx)
	if err != nil {
		return err
	}

	manager := services.From(ctx).Tenancy
	for _, company := range companies {
		conn, err := manager.Open(company)
		if err != nil {
			return err
		}

		found, err := model.Query[models.Bread]().WhereEq("slug", slug).Exists(conn.Context(ctx))
		if err != nil {
			return err
		}
		if found {
			return nil
		}
	}

	return fmt.Errorf("ninguna empresa tiene un LEAD con la dirección %q: créalo primero en el sitio central (LEAD) y vuelve a ejecutar el comando", slug)
}

// pages is the pages to copy: the ones named in --only, or all of them.
func (c *MakeScreen) pages() ([]string, error) {
	if c.only == "" {
		return screenPages, nil
	}

	var pages []string
	for _, page := range strings.Split(c.only, ",") {
		page = strings.TrimSpace(page)
		if !slices.Contains(screenPages, page) {
			return nil, fmt.Errorf("`%s` no es una página: usa Index, Show o Form", page)
		}
		if !slices.Contains(pages, page) {
			pages = append(pages, page)
		}
	}

	return pages, nil
}
