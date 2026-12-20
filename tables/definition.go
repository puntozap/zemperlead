// Package tables creates a table from the superadmin's screen and leaves its
// migration in the code, so the table also reaches the companies created later
// and the production database.
package tables

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/validation"

	"zemperlead/bread"
)

const (
	String    = "string"
	Text      = "text"
	Integer   = "integer"
	Decimal   = "decimal"
	Boolean   = "boolean"
	Date      = "date"
	DateTime  = "datetime"
	Reference = "reference"

	maxColumns   = 40
	maxLength    = 255
	defaultLenth = 255
)

// Types are the kinds of column the screen offers.
var Types = []string{String, Text, Integer, Decimal, Boolean, Date, DateTime, Reference}

var (
	tableName  = regexp.MustCompile(`^[a-z][a-z0-9_]{1,49}$`)
	columnName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)
	// kept by the app on every table: they can't be a column of the form.
	automatic = []string{"id", "created_at", "updated_at"}
)

// Column is one column of the new table. References names the table a
// Reference column points to.
type Column struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Length     int    `json:"length"`
	Nullable   bool   `json:"nullable"`
	Unique     bool   `json:"unique"`
	References string `json:"references"`
}

// Definition is what the superadmin fills in. Every table also gets an id and
// the created and updated timestamps.
type Definition struct {
	Name    string   `json:"name"`
	Columns []Column `json:"columns"`
}

// Check returns what is wrong with def. taken are the tables some company
// already has, and common the ones every company has: a Reference may only
// point to a table that exists everywhere, or the migration would fail in one.
func Check(def Definition, taken, common map[string]bool) validation.Errors {
	var errs validation.Errors

	switch {
	case !tableName.MatchString(def.Name) || strings.Contains(def.Name, "__"):
		errs.Add("name", "Usa minúsculas, números y guion bajo, empezando por una letra (2 a 50 caracteres).")
	case bread.IsSystem(def.Name):
		errs.Add("name", "Es el nombre de una tabla del sistema.")
	case taken[def.Name]:
		errs.Add("name", "Ya hay una tabla con ese nombre en alguna empresa.")
	}

	if len(def.Columns) == 0 {
		errs.Add("columns", "Agrega al menos una columna.")
	}

	return append(errs, checkColumns(def.Columns, common, nil, false)...)
}

// checkColumns checks the columns of a form. have are the columns the table
// already has, when columns are being added to a table that exists: those names
// are taken, and the ones that would break on the rows it already holds must
// accept empty (a date, a relation or a unique value can't be filled in for them).
func checkColumns(columns []Column, common, have map[string]bool, adding bool) validation.Errors {
	var errs validation.Errors

	if len(columns) > maxColumns {
		errs.Add("columns", fmt.Sprintf("Son demasiadas columnas: el máximo es %d.", maxColumns))

		return errs
	}

	seen := map[string]bool{}
	for i, col := range columns {
		key := func(field string) string { return fmt.Sprintf("columns.%d.%s", i, field) }

		switch {
		case !columnName.MatchString(col.Name) || strings.Contains(col.Name, "__"):
			errs.Add(key("name"), "Usa minúsculas, números y guion bajo, empezando por una letra.")
		case slices.Contains(automatic, col.Name):
			errs.Add(key("name"), "Esa columna ya la crea el sistema.")
		case have[col.Name]:
			errs.Add(key("name"), "La tabla ya tiene una columna con ese nombre.")
		case seen[col.Name]:
			errs.Add(key("name"), "Ya usaste ese nombre en otra columna.")
		}
		seen[col.Name] = true

		if !slices.Contains(Types, col.Type) {
			errs.Add(key("type"), "Elige un tipo de la lista.")

			continue
		}
		if col.Type == String && (col.Length < 0 || col.Length > maxLength) {
			errs.Add(key("length"), fmt.Sprintf("La longitud va de 1 a %d.", maxLength))
		}
		if col.Unique && slices.Contains([]string{Text, Boolean, DateTime}, col.Type) {
			errs.Add(key("unique"), "Este tipo no puede ser único.")
		}
		if adding && !col.Nullable && (col.Unique || slices.Contains([]string{Date, DateTime, Reference}, col.Type)) {
			errs.Add(key("nullable"), "En una tabla que ya tiene registros, esta columna debe poder quedar vacía.")
		}
		if col.Type != Reference {
			continue
		}

		switch {
		case !strings.HasSuffix(col.Name, "_id") || len(col.Name) <= 3:
			errs.Add(key("name"), "Una relación termina en «_id», por ejemplo «residente_id».")
		case col.References != "users" && (bread.IsSystem(col.References) || !common[col.References]):
			errs.Add(key("references"), "Elige una tabla que exista en todas las empresas.")
		}
	}

	return errs
}

// Build adds the table's columns to the blueprint. Source writes the same
// calls as code: keep the two in step.
func (def Definition) Build(table *schema.Blueprint) {
	table.ID()
	for _, col := range def.Columns {
		col.add(table)
	}
	table.Timestamps()
}

// add puts the column in the blueprint with what the form says about it.
func (col Column) add(table *schema.Blueprint) {
	column := col.build(table)
	if col.Nullable {
		column.Nullable()
	}
	if col.Unique {
		column.Unique()
	}
	if col.Type == Reference {
		column.References(col.References)
	}
}

func (col Column) build(table *schema.Blueprint) *db.Column {
	switch col.Type {
	case String:
		return table.String(col.Name).Length(col.length())
	case Text:
		return table.Text(col.Name)
	case Integer:
		return table.Integer(col.Name)
	case Decimal:
		return table.Decimal(col.Name, 12, 2)
	case Boolean:
		return table.Boolean(col.Name).Default(false)
	case Date:
		return table.Date(col.Name)
	case DateTime:
		return table.DateTime(col.Name)
	default:
		return table.ForeignID(col.Name)
	}
}

func (col Column) length() int {
	if col.Length == 0 {
		return defaultLenth
	}

	return col.Length
}
