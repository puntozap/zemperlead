// Package bread turns a table into screens: the superadmin says which columns
// of a table are listed, read, edited and added, and from then on a generic
// handler serves the table to anyone whose role allows it.
package bread

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"zemperlead/models"
)

// The kinds of field a column can be shown as.
const (
	Text     = "text"
	Textarea = "textarea"
	Email    = "email"
	Number   = "number"
	Decimal  = "decimal"
	Boolean  = "boolean"
	Date     = "date"
	DateTime = "datetime"
	Relation = "relation"
)

// The relations that are not a column of the table. A field of one of these kinds
// has a name of its own, and reads rows of another table: the children of a row
// (HasOne, HasMany, read only) or the rows linked to it through a pivot table
// (ManyToMany, which can be written).
const (
	HasOne     = "has_one"
	HasMany    = "has_many"
	ManyToMany = "many_to_many"
)

// Types are the kinds a column can be shown as; RelationKinds are the kinds of
// relation a field can stand for instead of a column.
var (
	Types         = []string{Text, Textarea, Email, Number, Decimal, Boolean, Date, DateTime, Relation}
	RelationKinds = []string{HasOne, HasMany, ManyToMany}
)

// IsVirtual says whether a field of kind stands for a relation, not a column.
func IsVirtual(kind string) bool { return slices.Contains(RelationKinds, kind) }

// systemTables belong to the app itself. A BREAD never opens them: it would let
// a role read passwords, or edit the permissions that guard everything else.
var systemTables = []string{
	"users", "roles", "permissions", "user_roles", "menu_items", "breads", "bread_fields",
	"chat_messages", "migrations", "sessions", "cache", "cache_locks", "jobs", "job_batches", "failed_jobs", "password_reset_tokens",
}

// IsSystem says whether name is a table of the app itself.
func IsSystem(name string) bool { return slices.Contains(systemTables, name) }

// kept by the app: they are filled in on every write, never edited by hand.
var timestampColumns = []string{"created_at", "updated_at"}

// Field is one column of a BREAD.
type Field struct {
	Column        string `json:"column"`
	Label         string `json:"label"`
	Type          string `json:"type"`
	Browse        bool   `json:"browse"`
	Read          bool   `json:"read"`
	Edit          bool   `json:"edit"`
	Add           bool   `json:"add"`
	Required      bool   `json:"required"`
	RelationTable string `json:"relation_table"`
	RelationLabel string `json:"relation_label"`
	// See models.BreadField: the keys and pivot of the relations that are not a column.
	RelationKey      string `json:"relation_key"`
	RelationPivot    string `json:"relation_pivot"`
	RelationPivotKey string `json:"relation_pivot_key"`
}

// Definition is what the superadmin fills in, and what gets stored.
type Definition struct {
	Table       string `json:"table"`
	Slug        string `json:"slug"`
	Singular    string `json:"singular"`
	Plural      string `json:"plural"`
	Icon        string `json:"icon"`
	Color       string `json:"color"`
	TitleColumn string `json:"title_column"`
	SortColumn  string `json:"sort_column"`
	SortDesc    bool   `json:"sort_desc"`
	// The side panel: the column that sets the period, what is summed, grouped
	// and filtered, and the text that helps whoever uses the screen.
	DateColumn string `json:"date_column"`
	Panel      Panel  `json:"panel"`
	Help       string `json:"help"`
	// The registered model and controller the BREAD uses; empty is the generic ones.
	Model      string  `json:"model"`
	Controller string  `json:"controller"`
	Fields     []Field `json:"fields"`
}

// TableStatus is a table of the tenant's database, as the superadmin sees it.
type TableStatus struct {
	Name     string  `json:"name"`
	Eligible bool    `json:"eligible"`
	Reason   string  `json:"reason"`
	BreadID  *int64  `json:"bread_id"`
	Slug     *string `json:"slug"`
}

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Tables lists the tables of the tenant of ctx and which ones a BREAD can be made on.
func Tables(ctx context.Context) ([]TableStatus, error) {
	tables, err := schema.Tables(ctx)
	if err != nil {
		return nil, err
	}

	made, err := model.Query[models.Bread]().Get(ctx)
	if err != nil {
		return nil, err
	}

	var out []TableStatus
	for _, table := range tables {
		if slices.Contains(systemTables, table.Name) {
			continue
		}

		status := TableStatus{Name: table.Name}
		status.Eligible, status.Reason, err = Eligible(ctx, table.Name)
		if err != nil {
			return nil, err
		}
		for _, bread := range made {
			if bread.TableName == table.Name {
				id, slug := bread.ID, bread.Slug
				status.BreadID, status.Slug = &id, &slug
			}
		}

		out = append(out, status)
	}

	return out, nil
}

// Eligible reports whether a BREAD can be made on table, and if not, why.
func Eligible(ctx context.Context, table string) (bool, string, error) {
	if slices.Contains(systemTables, table) {
		return false, "Es una tabla del sistema.", nil
	}
	if !identifier.MatchString(table) {
		return false, "Su nombre no es válido.", nil
	}

	columns, err := schema.Columns(ctx, table)
	if err != nil {
		return false, "", err
	}
	for _, column := range columns {
		if column.Name == "id" && column.AutoIncrement && isInteger(column.Type) {
			return true, "", nil
		}
	}

	return false, "Necesita una columna id numérica y automática.", nil
}

// Suggest proposes a definition for table from its columns: the type of each
// field, what is required, and which columns the list shows. The superadmin
// edits it before saving.
func Suggest(ctx context.Context, table string) (Definition, error) {
	ok, reason, err := Eligible(ctx, table)
	if err != nil {
		return Definition{}, err
	}
	if !ok {
		return Definition{}, &db.NotFoundError{Table: table + ": " + reason}
	}

	columns, err := schema.Columns(ctx, table)
	if err != nil {
		return Definition{}, err
	}
	keys, err := schema.ForeignKeys(ctx, table)
	if err != nil {
		return Definition{}, err
	}
	pointsTo := map[string]string{}
	for _, key := range keys {
		if len(key.Columns) == 1 {
			pointsTo[key.Columns[0]] = key.ForeignTable
		}
	}

	def := Definition{
		Table: table, Slug: strings.ReplaceAll(table, "_", "-"), Singular: titleize(table), Plural: titleize(table),
		Icon: "folder", Color: "brand",
	}
	browsed := 0
	for _, column := range columns {
		if column.Name == "id" || slices.Contains(timestampColumns, column.Name) {
			continue
		}

		field := Field{
			Column: column.Name, Label: titleize(strings.TrimSuffix(column.Name, "_id")), Type: guessType(column),
			Read: true, Edit: true, Add: true, Required: mustBeFilled(column),
		}
		foreign, ok := pointsTo[column.Name]
		if !ok && isInteger(column.Type) {
			foreign, ok = conventionTable(ctx, table, column.Name)
		}
		if ok {
			if usable, _, err := Eligible(ctx, foreign); err == nil && usable {
				if label := labelColumn(ctx, foreign); label != "" {
					field.Type, field.RelationTable, field.RelationLabel = Relation, foreign, label
				}
			}
		}
		if field.Type != Textarea && browsed < 5 {
			field.Browse = true
			browsed++
		}
		if def.TitleColumn == "" && field.Type == Text {
			def.TitleColumn = field.Column
		}

		def.Fields = append(def.Fields, field)
	}

	return def, nil
}

// conventionTable is the table a column called <thing>_id points at by name alone:
// the columns made on the screen carry no foreign key, so profession_id is matched
// to professions the way Laravel does. Only a table of the application counts.
func conventionTable(ctx context.Context, table, column string) (string, bool) {
	thing, found := strings.CutSuffix(column, "_id")
	if !found || thing == "" {
		return "", false
	}

	candidates := []string{thing, thing + "s", thing + "es"}
	if stem, ok := strings.CutSuffix(thing, "y"); ok {
		candidates = append(candidates, stem+"ies")
	}
	for _, candidate := range candidates {
		if candidate == table {
			continue
		}
		if usable, _, err := Eligible(ctx, candidate); err == nil && usable {
			return candidate, true
		}
	}

	return "", false
}

// mustBeFilled is a column the database refuses to leave empty.
func mustBeFilled(column db.ColumnInfo) bool {
	return !column.Nullable && column.Default == nil && !column.AutoIncrement
}

func guessType(column db.ColumnInfo) string {
	kind := strings.ToLower(column.Type)
	name := strings.ToLower(column.Name)

	switch {
	case kind == "tinyint(1)" || strings.HasPrefix(kind, "bool"):
		return Boolean
	case isInteger(kind):
		return Number
	case strings.HasPrefix(kind, "decimal") || strings.HasPrefix(kind, "numeric") || strings.HasPrefix(kind, "float") || strings.HasPrefix(kind, "double"):
		return Decimal
	case kind == "date":
		return Date
	case strings.HasPrefix(kind, "datetime") || strings.HasPrefix(kind, "timestamp"):
		return DateTime
	case strings.HasSuffix(kind, "text"):
		return Textarea
	case strings.Contains(name, "email") || strings.Contains(name, "correo"):
		return Email
	}

	return Text
}

func isInteger(kind string) bool {
	kind = strings.ToLower(kind)
	for _, prefix := range []string{"int", "bigint", "smallint", "mediumint", "tinyint"} {
		if strings.HasPrefix(kind, prefix) {
			return true
		}
	}

	return false
}

func isTextual(kind string) bool {
	kind = strings.ToLower(kind)

	return strings.HasPrefix(kind, "varchar") || strings.HasPrefix(kind, "char") || strings.HasSuffix(kind, "text")
}

// labelColumn picks the column that names a row of table when it is chosen
// from a list: nombre, name, title... or else the first text column.
func labelColumn(ctx context.Context, table string) string {
	columns, err := schema.Columns(ctx, table)
	if err != nil {
		return ""
	}

	for _, preferred := range []string{"nombre", "name", "titulo", "title", "label", "email"} {
		for _, column := range columns {
			if column.Name == preferred && isTextual(column.Type) {
				return column.Name
			}
		}
	}
	for _, column := range columns {
		if isTextual(column.Type) {
			return column.Name
		}
	}

	return ""
}

// maxLength is how many characters a text column holds.
func maxLength(kind string) int {
	kind = strings.ToLower(kind)
	if open := strings.Index(kind, "("); open > 0 && (strings.HasPrefix(kind, "varchar") || strings.HasPrefix(kind, "char")) {
		if n, err := strconv.Atoi(strings.TrimSuffix(kind[open+1:], ")")); err == nil {
			return n
		}
	}

	return 65535
}

func titleize(name string) string {
	words := strings.ReplaceAll(strings.TrimSpace(name), "_", " ")
	if words == "" {
		return ""
	}

	return strings.ToUpper(words[:1]) + words[1:]
}
