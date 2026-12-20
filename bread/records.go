package bread

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/mail"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/validation"

	"zemperlead/models"
)

// Record is one row of a BREAD's table, keyed by column. Relations also carry
// the label of the row they point at, under "<column>__label".
type Record map[string]any

// Option is a row of a related table, as offered in a selector.
type Option struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

const (
	dateLayout     = "2006-01-02"
	dateTimeLayout = "2006-01-02T15:04"
	optionLimit    = 500
)

// kind is how a column is read from the database.
type kind int

const (
	asInt kind = iota
	asString
	asBool
	asTime
)

type column struct {
	name   string
	kind   kind
	format string // layout for times
}

func (k kind) goType() reflect.Type {
	switch k {
	case asInt:
		return reflect.TypeFor[*int64]()
	case asBool:
		return reflect.TypeFor[*bool]()
	case asTime:
		return reflect.TypeFor[*time.Time]()
	}

	return reflect.TypeFor[*string]()
}

func columnOf(field models.BreadField) column {
	switch field.Type {
	case Number, Relation:
		return column{name: field.ColumnName, kind: asInt}
	case Boolean:
		return column{name: field.ColumnName, kind: asBool}
	case Date:
		return column{name: field.ColumnName, kind: asTime, format: dateLayout}
	case DateTime:
		return column{name: field.ColumnName, kind: asTime, format: dateTimeLayout}
	}

	return column{name: field.ColumnName, kind: asString}
}

// read runs q for cols and returns every row as a Record. Rows have no fixed Go
// type, so each one is read into a struct built for the columns asked for.
func read(ctx context.Context, q *db.Query, cols []column) ([]Record, error) {
	fields := make([]reflect.StructField, len(cols))
	names := make([]string, len(cols))
	for i, c := range cols {
		fields[i] = reflect.StructField{Name: fmt.Sprintf("C%d", i), Type: c.kind.goType(), Tag: reflect.StructTag(`db:"` + c.name + `"`)}
		names[i] = c.name
	}

	rows := reflect.New(reflect.SliceOf(reflect.StructOf(fields)))
	if err := q.Select(names...).GetInto(ctx, rows.Interface()); err != nil {
		return nil, err
	}

	out := make([]Record, rows.Elem().Len())
	for i := range out {
		row := rows.Elem().Index(i)
		record := Record{}
		for j, c := range cols {
			record[c.name] = value(row.Field(j), c)
		}
		out[i] = record
	}

	return out, nil
}

func value(v reflect.Value, c column) any {
	if v.IsNil() {
		return nil
	}
	v = v.Elem()

	if c.kind == asTime {
		return v.Interface().(time.Time).Format(c.format)
	}

	return v.Interface()
}

func isVirtual(field models.BreadField) bool { return IsVirtual(field.Type) }

// columnsOf is what to read from the table for fields: its id and the columns
// among them. A relation that is not a column is read apart.
func columnsOf(fields []models.BreadField) []column {
	cols := []column{{name: "id", kind: asInt}}
	for _, field := range fields {
		if !isVirtual(field) {
			cols = append(cols, columnOf(field))
		}
	}

	return cols
}

func (s Spec) table() *db.Query { return db.Table(s.Bread.TableName) }

// rows is the table limited by the scope of the BREAD's model, if it has one: every read,
// change and delete goes through it, so a row out of the scope can't be reached by its id.
func (s Spec) rows() *db.Query {
	q := s.table()
	if m, ok := s.Model(); ok && m.Scope != nil {
		q = m.Scope(q)
	}

	return q
}

func (s Spec) pick(use func(models.BreadField) bool) []models.BreadField {
	var out []models.BreadField
	for _, field := range s.Fields {
		if use(field) {
			out = append(out, field)
		}
	}

	return out
}

// Listing is a page of a BREAD's rows.
type Listing struct {
	Rows     []Record `json:"rows"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PerPage  int      `json:"per_page"`
	LastPage int      `json:"last_page"`
}

// List reads a page of rows with the browse columns, filtered by a text search
// over the textual ones, in the order the BREAD sets.
func (s Spec) List(ctx context.Context, search string, page, perPage int) (Listing, error) {
	browse := s.pick(func(f models.BreadField) bool { return f.InBrowse })
	search = strings.TrimSpace(search)

	filtered := func() *db.Query { return s.searched(search) }

	total, err := filtered().Count(ctx)
	if err != nil {
		return Listing{}, err
	}

	last := max(1, (total+perPage-1)/perPage)
	page = min(max(page, 1), last)

	order := "id"
	if s.Bread.SortColumn != nil {
		order = *s.Bread.SortColumn
	}
	q := filtered()
	if s.Bread.SortColumn == nil || s.Bread.SortDesc {
		q = q.OrderByDesc(order)
	} else {
		q = q.OrderBy(order)
	}
	q = q.OrderBy("id").Limit(perPage).Offset((page - 1) * perPage)

	rows, err := read(ctx, q, columnsOf(browse))
	if err != nil {
		return Listing{}, err
	}
	if err := s.addLabels(ctx, rows, browse); err != nil {
		return Listing{}, err
	}
	if err := s.addRelated(ctx, rows, browse); err != nil {
		return Listing{}, err
	}

	return Listing{Rows: rows, Total: total, Page: page, PerPage: perPage, LastPage: last}, nil
}

// searched is the table, limited to the rows where a text column that is
// listed contains search.
func (s Spec) searched(search string) *db.Query {
	q := s.rows()
	search = strings.TrimSpace(search)
	if search == "" {
		return q
	}

	pattern := "%" + escapeLike(search) + "%"

	return q.WhereGroup(func(q *db.Query) *db.Query {
		for _, field := range s.pick(func(f models.BreadField) bool { return f.InBrowse }) {
			if field.Type == Text || field.Type == Textarea || field.Type == Email {
				q = q.OrWhereLike(field.ColumnName, pattern, false)
			}
		}

		return q
	})
}

// Find reads one row with every column that can be read or edited.
func (s Spec) Find(ctx context.Context, id int64) (Record, bool, error) {
	fields := s.pick(func(f models.BreadField) bool { return f.InRead || f.InEdit })

	rows, err := read(ctx, s.rows().WhereEq("id", id).Limit(1), columnsOf(fields))
	if err != nil || len(rows) == 0 {
		return nil, false, err
	}
	if err := s.addLabels(ctx, rows, fields); err != nil {
		return nil, false, err
	}
	if err := s.addRelated(ctx, rows, fields); err != nil {
		return nil, false, err
	}

	return rows[0], true, nil
}

// addLabels adds, for each relation among fields, the label of the row it points at.
func (s Spec) addLabels(ctx context.Context, rows []Record, fields []models.BreadField) error {
	for _, field := range fields {
		if field.Type != Relation || field.RelationTable == nil || field.RelationLabel == nil {
			continue
		}

		var ids []int64
		for _, row := range rows {
			if id, ok := row[field.ColumnName].(int64); ok {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			continue
		}

		related, err := read(ctx, db.Table(*field.RelationTable).WhereIn("id", ids),
			[]column{{name: "id", kind: asInt}, {name: *field.RelationLabel, kind: asString}})
		if err != nil {
			return err
		}

		names := map[int64]any{}
		for _, row := range related {
			names[row["id"].(int64)] = row[*field.RelationLabel]
		}
		for _, row := range rows {
			if id, ok := row[field.ColumnName].(int64); ok {
				row[field.ColumnName+"__label"] = names[id]
			}
		}
	}

	return nil
}

// Options lists the rows a relation field can point at.
func Options(ctx context.Context, field models.BreadField) ([]Option, error) {
	if (field.Type != Relation && field.Type != ManyToMany) || field.RelationTable == nil || field.RelationLabel == nil {
		return nil, nil
	}

	rows, err := read(ctx, db.Table(*field.RelationTable).OrderBy(*field.RelationLabel).Limit(optionLimit),
		[]column{{name: "id", kind: asInt}, {name: *field.RelationLabel, kind: asString}})
	if err != nil {
		return nil, err
	}

	options := make([]Option, len(rows))
	for i, row := range rows {
		label, _ := row[*field.RelationLabel].(string)
		options[i] = Option{ID: row["id"].(int64), Label: label}
	}

	return options, nil
}

// Title names a record in headings: its title column, or its number.
func (s Spec) Title(record Record) string {
	if s.Bread.TitleColumn != nil {
		if text, ok := record[*s.Bread.TitleColumn].(string); ok && text != "" {
			return text
		}
	}

	return fmt.Sprintf("%s #%v", s.Bread.Singular, record["id"])
}

// Parse checks what a form sent against the fields that may be written (the
// add fields for a new row, the edit fields for an existing one) and returns the
// values to store. Anything the BREAD doesn't list is ignored, so a request can
// never write a column the superadmin didn't open.
func (s Spec) Parse(ctx context.Context, input map[string]any, adding bool) (db.Values, validation.Errors, error) {
	columns, err := schema.Columns(ctx, s.Bread.TableName)
	if err != nil {
		return nil, nil, err
	}
	lengths := map[string]int{}
	for _, c := range columns {
		lengths[c.Name] = maxLength(c.Type)
	}

	var invalid validation.Errors
	values := db.Values{}

	for _, field := range s.pick(func(f models.BreadField) bool {
		return !isVirtual(f) && ((adding && f.InAdd) || (!adding && f.InEdit))
	}) {
		parsed, message, err := s.parseField(ctx, field, input[field.ColumnName], lengths[field.ColumnName])
		if err != nil {
			return nil, nil, err
		}
		if message != "" {
			invalid.Add(field.ColumnName, message)

			continue
		}
		values[field.ColumnName] = parsed
	}

	return values, invalid, nil
}

func (s Spec) parseField(ctx context.Context, field models.BreadField, raw any, limit int) (any, string, error) {
	if field.Type == Boolean {
		return truthy(raw), "", nil
	}

	text := strings.TrimSpace(fmt.Sprint(raw))
	if raw == nil || text == "" {
		if field.Required {
			return nil, "Este campo es obligatorio.", nil
		}

		return nil, "", nil
	}

	switch field.Type {
	case Text, Textarea:
		if utf8.RuneCountInString(text) > limit {
			return nil, fmt.Sprintf("Máximo %d caracteres.", limit), nil
		}

		return text, "", nil
	case Email:
		address, err := mail.ParseAddress(text)
		if err != nil || address.Address != text || utf8.RuneCountInString(text) > limit {
			return nil, "Escribe un correo válido.", nil
		}

		return strings.ToLower(text), "", nil
	case Number:
		n, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return nil, "Escribe un número entero.", nil
		}

		return n, "", nil
	case Decimal:
		n, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, "Escribe un número.", nil
		}

		return text, "", nil
	case Date:
		day, err := time.Parse(dateLayout, text)
		if err != nil {
			return nil, "Escribe una fecha válida.", nil
		}

		return day, "", nil
	case DateTime:
		for _, layout := range []string{dateTimeLayout, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02 15:04"} {
			if moment, err := time.Parse(layout, text); err == nil {
				return moment, "", nil
			}
		}

		return nil, "Escribe una fecha y hora válidas.", nil
	case Relation:
		id, err := strconv.ParseInt(text, 10, 64)
		if err != nil || field.RelationTable == nil {
			return nil, "Elige una opción de la lista.", nil
		}
		exists, err := db.Table(*field.RelationTable).WhereEq("id", id).Exists(ctx)
		if err != nil {
			return nil, "", err
		}
		if !exists {
			return nil, "Elige una opción de la lista.", nil
		}

		return id, "", nil
	}

	return nil, "Tipo de campo desconocido.", nil
}

func truthy(raw any) bool {
	switch v := raw.(type) {
	case bool:
		return v
	case json.Number:
		return v.String() != "0"
	case float64:
		return v != 0
	case int64:
		return v != 0
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "on", "yes", "si", "sí":
			return true
		}
	}

	return false
}

// Create stores a new row and returns its id. A duplicate of a unique value
// comes back as a validation error, not a failure.
func (s Spec) Create(ctx context.Context, values db.Values, links Links) (int64, validation.Errors, error) {
	m, hooked := s.Model()
	if hooked && m.Rules != nil {
		if invalid := m.Rules(ctx, 0, values); len(invalid) > 0 {
			return 0, invalid, nil
		}
	}
	if hooked && m.Saving != nil {
		if err := m.Saving(ctx, 0, values); err != nil {
			return 0, nil, err
		}
	}
	if s.Bread.HasTimestamps {
		now := time.Now().UTC()
		values["created_at"], values["updated_at"] = now, now
	}

	var id int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if id, err = s.table().InsertGetID(ctx, values); err != nil {
			return err
		}
		if err := s.saveLinks(ctx, id, links); err != nil {
			return err
		}
		if hooked && m.Saved != nil {
			return m.Saved(ctx, id, true)
		}

		return nil
	})
	if db.IsUniqueViolation(err) {
		return 0, duplicate(), nil
	}

	return id, nil, err
}

// Update changes the row with id.
func (s Spec) Update(ctx context.Context, id int64, values db.Values, links Links) (validation.Errors, error) {
	m, hooked := s.Model()
	if hooked && m.Rules != nil {
		if invalid := m.Rules(ctx, id, values); len(invalid) > 0 {
			return invalid, nil
		}
	}
	if hooked && m.Saving != nil {
		if err := m.Saving(ctx, id, values); err != nil {
			return nil, err
		}
	}
	if s.Bread.HasTimestamps {
		values["updated_at"] = time.Now().UTC()
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if len(values) > 0 {
			if _, err := s.rows().WhereEq("id", id).Update(ctx, values); err != nil {
				return err
			}
		}
		if err := s.saveLinks(ctx, id, links); err != nil {
			return err
		}
		if hooked && m.Saved != nil {
			return m.Saved(ctx, id, false)
		}

		return nil
	})
	if db.IsUniqueViolation(err) {
		return duplicate(), nil
	}

	return nil, err
}

// Remove deletes the row with id. A row other rows depend on can't be deleted,
// and that is said, not failed.
func (s Spec) Remove(ctx context.Context, id int64) (validation.Errors, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Every many-to-many goes, whoever may see it: the links belong to the row.
		pivots, err := model.Query[models.BreadField]().WhereEq("bread_id", s.Bread.ID).WhereEq("type", ManyToMany).Get(ctx)
		if err != nil {
			return err
		}
		for _, field := range pivots {
			if field.RelationPivot != nil && field.RelationKey != nil {
				if _, err := db.Table(*field.RelationPivot).WhereEq(*field.RelationKey, id).Delete(ctx); err != nil {
					return err
				}
			}
		}

		_, err = s.rows().WhereEq("id", id).Delete(ctx)

		return err
	})
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "foreign key") {
		var invalid validation.Errors
		invalid.Add("form", "No se puede eliminar: otros registros dependen de este.")

		return invalid, nil
	}

	return nil, err
}

func duplicate() validation.Errors {
	var invalid validation.Errors
	invalid.Add("form", "Ya existe un registro con esos datos.")

	return invalid
}

func escapeLike(text string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(text)
}

const (
	// perParent caps how many related rows a record shows for one relation.
	perParent = 50
	// relatedLimit caps the related rows read for a whole page.
	relatedLimit = 5000
	// maxLinks is how many rows a many-to-many may be given at once.
	maxLinks = 500
)

// addRelated adds to each row, under the name of each relation among fields that
// is not a column, the rows it is related to.
func (s Spec) addRelated(ctx context.Context, rows []Record, fields []models.BreadField) error {
	var ids []int64
	for _, row := range rows {
		if id, ok := row["id"].(int64); ok {
			ids = append(ids, id)
		}
	}

	for _, field := range fields {
		if !isVirtual(field) || len(ids) == 0 || field.RelationTable == nil || field.RelationLabel == nil || field.RelationKey == nil {
			continue
		}

		var related map[int64][]Option
		var err error
		if field.Type == ManyToMany {
			related, err = s.linkedRows(ctx, field, ids)
		} else {
			related, err = s.childRows(ctx, field, ids)
		}
		if err != nil {
			return err
		}

		for _, row := range rows {
			options := related[row["id"].(int64)]
			if options == nil {
				options = []Option{}
			}
			row[field.ColumnName] = options
		}
	}

	return nil
}

// childRows reads the rows of the related table that point at ids, by label.
func (s Spec) childRows(ctx context.Context, field models.BreadField, ids []int64) (map[int64][]Option, error) {
	label, key := *field.RelationLabel, *field.RelationKey

	rows, err := read(ctx, db.Table(*field.RelationTable).WhereIn(key, ids).OrderBy(label).OrderBy("id").Limit(relatedLimit),
		[]column{{name: "id", kind: asInt}, {name: key, kind: asInt}, {name: label, kind: asString}})
	if err != nil {
		return nil, err
	}

	limit := perParent
	if field.Type == HasOne {
		limit = 1
	}

	out := map[int64][]Option{}
	for _, row := range rows {
		parent, ok := row[key].(int64)
		if !ok || len(out[parent]) >= limit {
			continue
		}
		text, _ := row[label].(string)
		out[parent] = append(out[parent], Option{ID: row["id"].(int64), Label: text})
	}

	return out, nil
}

// linkedRows reads, through the pivot table, the rows of the related table
// linked to each of ids, by label.
func (s Spec) linkedRows(ctx context.Context, field models.BreadField, ids []int64) (map[int64][]Option, error) {
	if field.RelationPivot == nil || field.RelationPivotKey == nil {
		return nil, nil
	}
	self, other, label := *field.RelationKey, *field.RelationPivotKey, *field.RelationLabel

	links, err := read(ctx, db.Table(*field.RelationPivot).WhereIn(self, ids).Limit(relatedLimit),
		[]column{{name: self, kind: asInt}, {name: other, kind: asInt}})
	if err != nil {
		return nil, err
	}

	var relatedIDs []int64
	for _, link := range links {
		if id, ok := link[other].(int64); ok && !slices.Contains(relatedIDs, id) {
			relatedIDs = append(relatedIDs, id)
		}
	}
	if len(relatedIDs) == 0 {
		return nil, nil
	}

	rows, err := read(ctx, db.Table(*field.RelationTable).WhereIn("id", relatedIDs),
		[]column{{name: "id", kind: asInt}, {name: label, kind: asString}})
	if err != nil {
		return nil, err
	}
	named := map[int64]Option{}
	for _, row := range rows {
		text, _ := row[label].(string)
		named[row["id"].(int64)] = Option{ID: row["id"].(int64), Label: text}
	}

	out := map[int64][]Option{}
	for _, link := range links {
		parent, _ := link[self].(int64)
		if option, ok := named[link[other].(int64)]; ok && len(out[parent]) < perParent {
			out[parent] = append(out[parent], option)
		}
	}
	for _, options := range out {
		sort.SliceStable(options, func(i, j int) bool {
			if options[i].Label != options[j].Label {
				return options[i].Label < options[j].Label
			}

			return options[i].ID < options[j].ID
		})
	}

	return out, nil
}

// Links are the rows each many-to-many of a record is to be linked to, by the
// name of the relation. A relation that is not in it is left as it is.
type Links map[string][]int64

// ParseLinks checks the many-to-many relations a form sent: every id must be a
// row of the related table. A new record that sends none is linked to nothing.
func (s Spec) ParseLinks(ctx context.Context, input map[string]any, adding bool) (Links, validation.Errors, error) {
	var invalid validation.Errors
	links := Links{}

	for _, field := range s.pick(func(f models.BreadField) bool {
		return f.Type == ManyToMany && ((adding && f.InAdd) || (!adding && f.InEdit))
	}) {
		raw, sent := input[field.ColumnName]
		if !sent {
			if !adding {
				continue
			}
			raw = []any{}
		}

		ids, message := linkIDs(raw)
		switch {
		case message != "":
		case len(ids) == 0 && field.Required:
			message = "Elige al menos una opción."
		case len(ids) > 0 && field.RelationTable != nil:
			found, err := db.Table(*field.RelationTable).WhereIn("id", ids).Count(ctx)
			if err != nil {
				return nil, nil, err
			}
			if found != len(ids) {
				message = "Elige opciones de la lista."
			}
		}
		if message != "" {
			invalid.Add(field.ColumnName, message)

			continue
		}
		links[field.ColumnName] = ids
	}

	return links, invalid, nil
}

// linkIDs reads the list of ids a form sent, without repeats.
func linkIDs(raw any) ([]int64, string) {
	list, ok := raw.([]any)
	if !ok {
		return nil, "Elige opciones de la lista."
	}
	if len(list) > maxLinks {
		return nil, fmt.Sprintf("Elige hasta %d opciones.", maxLinks)
	}

	ids := []int64{}
	for _, item := range list {
		var id int64
		switch v := item.(type) {
		case float64:
			id = int64(v)
			if float64(id) != v {
				return nil, "Elige opciones de la lista."
			}
		case json.Number:
			n, err := v.Int64()
			if err != nil {
				return nil, "Elige opciones de la lista."
			}
			id = n
		case int64:
			id = v
		case int:
			id = int64(v)
		case string:
			n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				return nil, "Elige opciones de la lista."
			}
			id = n
		default:
			return nil, "Elige opciones de la lista."
		}
		if id < 1 {
			return nil, "Elige opciones de la lista."
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	return ids, ""
}

// saveLinks makes each relation in links hold exactly the rows it names.
func (s Spec) saveLinks(ctx context.Context, id int64, links Links) error {
	for _, field := range s.Fields {
		ids, sent := links[field.ColumnName]
		if !sent || field.Type != ManyToMany || field.RelationPivot == nil || field.RelationKey == nil || field.RelationPivotKey == nil {
			continue
		}
		pivot, self, other := *field.RelationPivot, *field.RelationKey, *field.RelationPivotKey

		if _, err := db.Table(pivot).WhereEq(self, id).Delete(ctx); err != nil {
			return err
		}
		if len(ids) == 0 {
			continue
		}

		columns, err := schema.Columns(ctx, pivot)
		if err != nil {
			return err
		}
		stamped := hasAll(columns, timestampColumns...)
		now := time.Now().UTC()

		rows := make([]db.Values, len(ids))
		for i, related := range ids {
			rows[i] = db.Values{self: id, other: related}
			if stamped {
				rows[i]["created_at"], rows[i]["updated_at"] = now, now
			}
		}
		if err := db.Table(pivot).Insert(ctx, rows...); err != nil {
			return err
		}
	}

	return nil
}

// Allowing returns the BREAD without the relations to a table that has a BREAD
// of its own the user may not browse: a relation shows what is in another table,
// so it must not show more than that table's own screens would.
func (s Spec) Allowing(ctx context.Context, may func(slug string) (bool, error)) (Spec, error) {
	if !slices.ContainsFunc(s.Fields, isVirtual) {
		return s, nil
	}

	made, err := model.Query[models.Bread]().Get(ctx)
	if err != nil {
		return s, err
	}
	slugs := map[string]string{}
	for _, bread := range made {
		slugs[bread.TableName] = bread.Slug
	}

	var kept []models.BreadField
	for _, field := range s.Fields {
		if isVirtual(field) && field.RelationTable != nil {
			if slug, has := slugs[*field.RelationTable]; has {
				allowed, err := may(slug)
				if err != nil {
					return s, err
				}
				if !allowed {
					continue
				}
			}
		}
		kept = append(kept, field)
	}
	s.Fields = kept

	return s, nil
}
