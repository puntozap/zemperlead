package tables

import (
	"bytes"
	"fmt"
	"go/format"
	"strings"
	"time"

	"go.laravel.com/schema"
	"go.laravel.com/validation"

	"zemperlead/bread"
)

// Addition is the columns to add to a table every company already has. Nothing
// is changed or dropped: a column that exists stays as it is.
type Addition struct {
	Table   string   `json:"table"`
	Columns []Column `json:"columns"`
}

// CheckAddition returns what is wrong with add. common are the tables every
// company has, and have the columns the table already has in any of them.
func CheckAddition(add Addition, common, have map[string]bool) validation.Errors {
	var errs validation.Errors

	switch {
	case add.Table == "users" || bread.IsSystem(add.Table):
		errs.Add("table", "Esa tabla es del sistema y no se cambia desde aquí.")
	case !common[add.Table]:
		errs.Add("table", "Elige una tabla que exista en todas las empresas.")
	}
	if len(add.Columns) == 0 {
		errs.Add("columns", "Agrega al menos una columna.")
	}

	return append(errs, checkColumns(add.Columns, common, have, true)...)
}

// Build adds the columns to the table's blueprint. Source writes the same calls as code.
func (add Addition) Build(table *schema.Blueprint) {
	for _, col := range add.Columns {
		col.add(table)
	}
}

// names are the columns the addition makes.
func (add Addition) names() []string {
	out := make([]string, len(add.Columns))
	for i, col := range add.Columns {
		out[i] = col.Name
	}

	return out
}

// NewAdditionMigration names and renders the migration that adds the columns.
func NewAdditionMigration(add Addition, at time.Time) (Migration, error) {
	names := add.names()
	shown := names[:min(len(names), 3)]

	var pascals strings.Builder
	for _, name := range shown {
		pascals.WriteString(pascal(name))
	}
	m := Migration{
		Name: at.UTC().Format("2006_01_02_150405") + "_add_" + strings.Join(shown, "_") + "_to_" + add.Table + "_table",
		Func: "add" + pascals.String() + "To" + pascal(add.Table) + "Table",
	}

	var src bytes.Buffer
	fmt.Fprintf(&src, "package tenantmigrations\n\nimport (\n\t\"context\"\n\n\t\"go.laravel.com/schema\"\n)\n\n")
	fmt.Fprintf(&src, "// %s adds columns to the %q table, made from the superadmin's screen.\n", m.Func, add.Table)
	fmt.Fprintf(&src, "func %s(ctx context.Context) error {\n", m.Func)
	fmt.Fprintf(&src, "\treturn schema.Alter(ctx, %q, func(table *schema.Blueprint) {\n", add.Table)
	for _, col := range add.Columns {
		fmt.Fprintf(&src, "\t\t%s\n", col.source())
	}
	fmt.Fprintf(&src, "\t})\n}\n")

	code, err := format.Source(src.Bytes())
	if err != nil {
		return Migration{}, fmt.Errorf("tables: el código generado no es válido: %w", err)
	}
	m.Code = code

	return m, nil
}
