package commands

import (
	"context"
	"flag"
	"fmt"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/services"
)

// pageSlug is also the name of the Go package, so it is letters and digits only.
var pageSlug = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

// MakePage writes a page of its own that brings several tables together: the handler with one
// struct per table, and the React page that shows them. It is not tied to a LEAD.
type MakePage struct {
	tables, handlers, views string
}

func (*MakePage) Name() string { return "make:page" }
func (*MakePage) Description() string {
	return "Create a page of your own that brings together several tables"
}

func (*MakePage) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Description: "The page's address and permission, such as summary", Required: true}}
}

func (c *MakePage) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.tables, "tables", "", "The `tables` the page reads, separated by commas (required)")
	flags.StringVar(&c.handlers, "handlers", "handlers", "The folder that holds the handlers")
	flags.StringVar(&c.views, "views", "resources/js/pages", "The folder that holds the pages")
}

type pageColumn struct {
	name, goName, goType, tsType string
	usesTime                     bool
}

type pageTable struct {
	name, structName, varName string
	columns                   []pageColumn
	ordered                   bool
}

func (c *MakePage) Run(ctx context.Context, out *console.Console) error {
	slug := out.Args[0]
	if !pageSlug.MatchString(slug) || token.IsKeyword(slug) {
		return console.Usagef("`%s` no es un nombre válido: usa minúsculas y números, empezando por una letra, y que no sea una palabra reservada de Go", slug)
	}

	names, err := c.tableNames()
	if err != nil {
		return console.Usagef("%v", err)
	}

	tables, err := readTables(ctx, names)
	if err != nil {
		return err
	}

	handlerFile := filepath.Join(c.handlers, slug, slug+".go")
	viewFile := filepath.Join(c.views, studly(slug), "Index.tsx")
	for _, path := range []string{handlerFile, viewFile} {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("ya existe %s: no se sobrescribe; bórralo primero si quieres empezar de nuevo", filepath.ToSlash(path))
		}
	}

	source, err := format.Source([]byte(pageHandler(slug, tables)))
	if err != nil {
		return err
	}
	for path, body := range map[string][]byte{handlerFile: source, viewFile: []byte(pageView(slug, tables))} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, body, 0o644); err != nil {
			return err
		}
		out.Stepf("%s", filepath.ToSlash(path))
	}

	out.Linef("")
	out.Linef("Faltan tres pasos a mano:")
	out.Linef("1. En routes/web.go, importa \"zemperlead/handlers/%s\" y, dentro del grupo con RequireTenant, añade:", slug)
	out.Linef("     route.Get(\"/%s\", %s.Index).Name(\"%s.index\")", slug, slug, slug)
	out.Linef("2. En rbac/rbac.go, añade a Resources: {Key: %q, Label: %q}", slug, studly(slug))
	out.Linef("   y una migración de empresa que llame a rbac.SeedDefaultRoles(ctx), para las empresas que ya existen.")
	out.Linef("3. En el menú de la empresa, crea un ítem con la URL /%s y el recurso %s.", slug, slug)

	return nil
}

// tableNames is the --tables flag as a list, without repeats.
func (c *MakePage) tableNames() ([]string, error) {
	if strings.TrimSpace(c.tables) == "" {
		return nil, fmt.Errorf("indica las tablas con --tables=una,otra")
	}

	var names []string
	for _, name := range strings.Split(c.tables, ",") {
		name = strings.TrimSpace(name)
		switch {
		case !controllerTable.MatchString(name):
			return nil, fmt.Errorf("`%s` no es un nombre de tabla válido", name)
		case bread.IsSystem(name):
			return nil, fmt.Errorf("`%s` es una tabla del sistema: una página no puede leerla", name)
		case !slices.Contains(names, name):
			names = append(names, name)
		}
	}

	return names, nil
}

// readTables reads the columns of tables from the first active company that has all of them.
func readTables(ctx context.Context, names []string) ([]pageTable, error) {
	companies, err := model.Query[models.Tenant]().WhereEq("active", true).OrderBy("slug").Get(ctx)
	if err != nil {
		return nil, err
	}

	manager := services.From(ctx).Tenancy
	for _, company := range companies {
		conn, err := manager.Open(company)
		if err != nil {
			return nil, err
		}
		inCompany := conn.Context(ctx)

		existing, err := schema.Tables(inCompany)
		if err != nil {
			return nil, err
		}
		have := map[string]bool{}
		for _, table := range existing {
			have[table.Name] = true
		}
		if !slices.ContainsFunc(names, func(name string) bool { return !have[name] }) {
			return describeTables(inCompany, names)
		}
	}

	return nil, fmt.Errorf("ninguna empresa activa tiene todas estas tablas: %s. Créalas primero (sitio central, Base de datos)", strings.Join(names, ", "))
}

func describeTables(ctx context.Context, names []string) ([]pageTable, error) {
	tables := make([]pageTable, 0, len(names))
	for _, name := range names {
		columns, err := schema.Columns(ctx, name)
		if err != nil {
			return nil, err
		}

		table := pageTable{name: name, structName: studly(name) + "Row"}
		table.varName = strings.ToLower(studly(name)[:1]) + studly(name)[1:] + "Rows"
		for _, column := range columns {
			table.ordered = table.ordered || column.Name == "id"
			table.columns = append(table.columns, describeColumn(column))
		}
		tables = append(tables, table)
	}

	return tables, nil
}

func describeColumn(column db.ColumnInfo) pageColumn {
	kind := strings.ToLower(column.Type)
	goType, tsType := "string", "string"
	usesTime := false

	switch {
	case kind == "tinyint(1)" || strings.HasPrefix(kind, "bool"):
		goType, tsType = "bool", "boolean"
	case strings.HasPrefix(kind, "int"), strings.HasPrefix(kind, "bigint"), strings.HasPrefix(kind, "smallint"), strings.HasPrefix(kind, "mediumint"), strings.HasPrefix(kind, "tinyint"):
		goType, tsType = "int64", "number"
	case strings.HasPrefix(kind, "decimal"), strings.HasPrefix(kind, "numeric"), strings.HasPrefix(kind, "float"), strings.HasPrefix(kind, "double"):
		goType, tsType = "float64", "number"
	case kind == "date", strings.HasPrefix(kind, "datetime"), strings.HasPrefix(kind, "timestamp"):
		goType, usesTime = "time.Time", true
	}

	if column.Nullable {
		goType, tsType = "*"+goType, tsType+" | null"
	}

	goName := studly(column.Name)
	if column.Name == "id" {
		goName = "ID"
	}

	return pageColumn{name: column.Name, goName: goName, goType: goType, tsType: tsType, usesTime: usesTime}
}

func pageHandler(slug string, tables []pageTable) string {
	var b strings.Builder

	names := make([]string, len(tables))
	usesTime := false
	for i, table := range tables {
		names[i] = table.name
		for _, column := range table.columns {
			usesTime = usesTime || column.usesTime
		}
	}

	fmt.Fprintf(&b, "// Package %s is a page of its own that brings together the tables %s.\npackage %s\n\nimport (\n", slug, strings.Join(names, ", "), slug)
	if usesTime {
		b.WriteString("\t\"time\"\n\n")
	}
	b.WriteString("\t\"go.laravel.com/auth\"\n\t\"go.laravel.com/db\"\n\t\"go.laravel.com/inertia\"\n\t\"go.laravel.com/web\"\n\n\t\"zemperlead/policies\"\n\t\"zemperlead/rbac\"\n)\n\n")
	b.WriteString("// rowLimit is how many rows of each table the page shows.\nconst rowLimit = 100\n\n")

	for _, table := range tables {
		fmt.Fprintf(&b, "// %s is a row of the %q table.\ntype %s struct {\n", table.structName, table.name, table.structName)
		for _, column := range table.columns {
			fmt.Fprintf(&b, "\t%s %s `db:%q json:%q`\n", column.goName, column.goType, column.name, column.name)
		}
		b.WriteString("}\n\n")
	}

	fmt.Fprintf(&b, "func Index(r *web.Request) *web.Response {\n\tif err := auth.Authorize(r, policies.Can(%q, rbac.Browse)); err != nil {\n\t\treturn web.Fail(err)\n\t}\n\n", slug)
	for _, table := range tables {
		query := fmt.Sprintf("db.Table(%q)", table.name)
		if table.ordered {
			query += ".OrderBy(\"id\")"
		}
		fmt.Fprintf(&b, "\t%s, err := %s.Limit(rowLimit).Get[%s](r)\n\tif err != nil {\n\t\treturn web.Fail(err)\n\t}\n\n", table.varName, query, table.structName)
	}

	fmt.Fprintf(&b, "\treturn inertia.Render(%q, inertia.Props{\n", studly(slug)+"/Index")
	for _, table := range tables {
		fmt.Fprintf(&b, "\t\t%q: %s,\n", table.name, table.varName)
	}
	b.WriteString("\t})\n}\n")

	return b.String()
}

func pageView(slug string, tables []pageTable) string {
	var b strings.Builder

	b.WriteString("import { Head } from '@inertiajs/react';\n\nimport Window from '../../components/window/Window';\n\n")

	for _, table := range tables {
		// A type alias, not an interface: only an alias fits the Record the section takes.
		fmt.Fprintf(&b, "type %s = {\n", table.structName)
		for _, column := range table.columns {
			fmt.Fprintf(&b, "    %s: %s;\n", column.name, column.tsType)
		}
		b.WriteString("};\n\n")
	}

	b.WriteString("interface Props {\n")
	for _, table := range tables {
		fmt.Fprintf(&b, "    %s: %s[];\n", table.name, table.structName)
	}
	b.WriteString("}\n\n")

	b.WriteString(`function Section({ title, columns, rows }: { title: string; columns: string[]; rows: Record<string, unknown>[] }) {
    return (
        <section className="mb-8">
            <h2 className="mb-2 text-sm font-semibold">{title}</h2>
            {rows.length === 0 ? (
                <p className="text-sm text-zinc-500">Sin registros.</p>
            ) : (
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                        <thead>
                            <tr>
                                {columns.map((column) => (
                                    <th key={column} className="px-2 py-1 font-medium">
                                        {column}
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody>
                            {rows.map((row, index) => (
                                <tr key={index} className="border-t border-zinc-200 dark:border-zinc-700">
                                    {columns.map((column) => (
                                        <td key={column} className="px-2 py-1">
                                            {String(row[column] ?? '')}
                                        </td>
                                    ))}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </section>
    );
}

`)

	props := make([]string, len(tables))
	for i, table := range tables {
		props[i] = table.name
	}
	fmt.Fprintf(&b, "export default function Index({ %s }: Props) {\n    return (\n        <>\n            <Head title=%q />\n            <Window title=%q>\n", strings.Join(props, ", "), studly(slug), studly(slug))
	for _, table := range tables {
		names := make([]string, len(table.columns))
		for i, column := range table.columns {
			names[i] = fmt.Sprintf("%q", column.name)
		}
		fmt.Fprintf(&b, "                <Section title=%q columns={[%s]} rows={%s} />\n", table.name, strings.Join(names, ", "), table.name)
	}
	b.WriteString("            </Window>\n        </>\n    );\n}\n")

	return b.String()
}
