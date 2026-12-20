package tables

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// registry is the file that lists the company migrations in order.
const registry = "tenantmigrations.go"

var listStart = regexp.MustCompile(`(?m)^var All = \[\]db\.Migration\{\n`)

// Migration is the file this package writes for one new table.
type Migration struct {
	Name string // 2026_12_16_153045_create_pagos_table
	Func string // createPagosTable
	Code []byte
}

// NewMigration names and renders the migration that creates def.Name.
func NewMigration(def Definition, at time.Time) (Migration, error) {
	m := Migration{
		Name: at.UTC().Format("2006_01_02_150405") + "_create_" + def.Name + "_table",
		Func: "create" + pascal(def.Name) + "Table",
	}

	var src bytes.Buffer
	fmt.Fprintf(&src, "package tenantmigrations\n\nimport (\n\t\"context\"\n\n\t\"go.laravel.com/schema\"\n)\n\n")
	fmt.Fprintf(&src, "// %s creates the %q table, made from the superadmin's screen.\n", m.Func, def.Name)
	fmt.Fprintf(&src, "func %s(ctx context.Context) error {\n", m.Func)
	fmt.Fprintf(&src, "\treturn schema.Create(ctx, %q, func(table *schema.Blueprint) {\n\t\ttable.ID()\n", def.Name)
	for _, col := range def.Columns {
		fmt.Fprintf(&src, "\t\t%s\n", col.source())
	}
	fmt.Fprintf(&src, "\t\ttable.Timestamps()\n\t})\n}\n")

	code, err := format.Source(src.Bytes())
	if err != nil {
		return Migration{}, fmt.Errorf("tables: el código generado no es válido: %w", err)
	}
	m.Code = code

	return m, nil
}

func (col Column) source() string {
	var call string
	switch col.Type {
	case String:
		call = fmt.Sprintf("table.String(%q).Length(%d)", col.Name, col.length())
	case Text:
		call = fmt.Sprintf("table.Text(%q)", col.Name)
	case Integer:
		call = fmt.Sprintf("table.Integer(%q)", col.Name)
	case Decimal:
		call = fmt.Sprintf("table.Decimal(%q, 12, 2)", col.Name)
	case Boolean:
		call = fmt.Sprintf("table.Boolean(%q).Default(false)", col.Name)
	case Date:
		call = fmt.Sprintf("table.Date(%q)", col.Name)
	case DateTime:
		call = fmt.Sprintf("table.DateTime(%q)", col.Name)
	default:
		call = fmt.Sprintf("table.ForeignID(%q)", col.Name)
	}

	if col.Nullable {
		call += ".Nullable()"
	}
	if col.Unique {
		call += ".Unique()"
	}
	if col.Type == Reference {
		call += fmt.Sprintf(".References(%q)", col.References)
	}

	return call
}

func pascal(name string) string {
	var out strings.Builder
	for part := range strings.SplitSeq(name, "_") {
		if part != "" {
			out.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}

	return out.String()
}

// Writable says whether dir holds the registry, which is the case where the
// source code is on disk: in development, not in a deployed binary.
func Writable(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, registry))

	return err == nil && !info.IsDir()
}

// Free reports why m can't be written in dir: a file with that name is already
// there.
func Free(dir string, m Migration) error {
	if _, err := os.Stat(filepath.Join(dir, m.Name+".go")); err == nil {
		return errors.New("ya existe un archivo de migración con ese nombre")
	}

	taken, err := declared(dir, m.Func)
	if err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("ya existe una función %s en las migraciones", m.Func)
	}

	return nil
}

// Distinct gives m a function name nobody in dir uses yet. The history of a
// table repeats itself: a column that was added, dropped and added again makes
// the same name each time, and old migrations are never deleted.
func Distinct(dir string, m Migration) (Migration, error) {
	base := m.Func

	for n := 2; ; n++ {
		taken, err := declared(dir, m.Func)
		if err != nil {
			return m, err
		}
		if !taken {
			return m, nil
		}

		next := base + strconv.Itoa(n)
		m.Code = bytes.ReplaceAll(m.Code, []byte(m.Func), []byte(next))
		m.Func = next
	}
}

// declared says whether a file in dir already declares the function.
func declared(dir, name string) (bool, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return false, err
	}

	declaration := []byte("func " + name + "(")
	for _, file := range files {
		body, err := os.ReadFile(file)
		if err != nil {
			return false, err
		}
		if bytes.Contains(body, declaration) {
			return true, nil
		}
	}

	return false, nil
}

// Write saves the migration in dir and adds it to the end of the list. It
// returns a function that puts everything back as it was.
func Write(dir string, m Migration) (undo func(), err error) {
	file := filepath.Join(dir, m.Name+".go")
	list := filepath.Join(dir, registry)

	original, err := os.ReadFile(list)
	if err != nil {
		return nil, err
	}
	registered, err := register(original, m)
	if err != nil {
		return nil, err
	}

	if err := os.WriteFile(file, m.Code, 0o644); err != nil {
		return nil, err
	}
	undo = func() {
		_ = os.Remove(file)
		_ = os.WriteFile(list, original, 0o644)
	}
	if err := os.WriteFile(list, registered, 0o644); err != nil {
		undo()

		return nil, err
	}

	return undo, nil
}

// register adds m before the closing brace of the All list. The file may come
// with Windows line endings; the result is gofmt'd, so it leaves with Unix ones.
func register(src []byte, m Migration) ([]byte, error) {
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	start := listStart.FindIndex(src)
	if start == nil {
		return nil, errors.New("tables: no encuentro la lista All en tenantmigrations.go")
	}
	end := bytes.Index(src[start[1]:], []byte("\n}"))
	if end < 0 {
		return nil, errors.New("tables: la lista All de tenantmigrations.go no cierra")
	}
	at := start[1] + end + 1

	entry := fmt.Sprintf("\t{Name: %q, Run: %s},\n", m.Name, m.Func)
	out := append(append(append([]byte{}, src[:at]...), entry...), src[at:]...)

	return format.Source(out)
}
