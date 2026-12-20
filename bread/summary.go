package bread

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/validation"

	"zemperlead/models"
)

const (
	groupLimit = 10
	// maxDays keeps one summary from scanning the whole table.
	maxDays = 366
)

// SummaryQuery is what the person asks of the panel: a period (days, as
// 2006-01-02), a text to look for and a value for some of the filters.
type SummaryQuery struct {
	From    string
	To      string
	Search  string
	Filters map[string]string
}

// Total is one summed column.
type Total struct {
	Column string  `json:"column"`
	Label  string  `json:"label"`
	Value  float64 `json:"value"`
}

// Group is one value of the column the results are broken down by.
type Group struct {
	Label  string    `json:"label"`
	Count  int       `json:"count"`
	Totals []float64 `json:"totals"`
}

// Filter says which filters the panel offers, so the screen can draw them.
type Filter struct {
	Column  string   `json:"column"`
	Label   string   `json:"label"`
	Type    string   `json:"type"`
	Options []Option `json:"options"`
}

// Summary is the result of a period.
type Summary struct {
	From       string   `json:"from"`
	To         string   `json:"to"`
	DateColumn string   `json:"date_column"`
	Count      int      `json:"count"`
	Totals     []Total  `json:"totals"`
	GroupBy    string   `json:"group_by"`
	GroupLabel string   `json:"group_label"`
	Groups     []Group  `json:"groups"`
	Filters    []Filter `json:"filters"`
}

// Month is the period the panel opens with: the month that day is in.
func Month(day time.Time) (from, to string) {
	first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, day.Location())

	return first.Format(dateLayout), first.AddDate(0, 1, -1).Format(dateLayout)
}

// Summarize counts and adds up the rows of the period. Every column name comes
// from the panel the superadmin stored and is checked against the table again
// here; what the person sends only ever travels as a value.
func (s Spec) Summarize(ctx context.Context, query SummaryQuery) (Summary, validation.Errors, error) {
	var invalid validation.Errors

	columns, err := schema.Columns(ctx, s.Bread.TableName)
	if err != nil {
		return Summary{}, nil, err
	}
	has := func(name string) bool {
		return slices.ContainsFunc(columns, func(c db.ColumnInfo) bool { return c.Name == name })
	}

	panel := s.PanelOf()
	dateColumn := s.DateColumn()
	if dateColumn != "" && !has(dateColumn) {
		dateColumn = ""
	}

	if query.From == "" || query.To == "" {
		query.From, query.To = Month(time.Now())
	}
	from, errFrom := time.Parse(dateLayout, query.From)
	to, errTo := time.Parse(dateLayout, query.To)
	switch {
	case errFrom != nil || errTo != nil:
		invalid.Add("from", "Usa fechas con el formato año-mes-día.")
	case to.Before(from):
		invalid.Add("from", "La fecha de inicio debe ser anterior a la de fin.")
	case to.Sub(from) > maxDays*24*time.Hour:
		invalid.Add("from", "El periodo puede abarcar hasta 366 días.")
	}
	if len(invalid) > 0 {
		return Summary{}, invalid, nil
	}

	summary := Summary{From: query.From, To: query.To, DateColumn: dateColumn, Totals: []Total{}, Groups: []Group{}, Filters: []Filter{}}

	byColumn := map[string]models.BreadField{}
	for _, field := range s.Fields {
		byColumn[field.ColumnName] = field
	}

	sums := slices.DeleteFunc(slices.Clone(panel.Sum), func(c string) bool { return !has(c) || !slices.Contains([]string{Number, Decimal}, byColumn[c].Type) })
	filtered := func() *db.Query {
		q := s.searched(query.Search)
		if dateColumn != "" {
			q = q.WhereGe(dateColumn, query.From).WhereLt(dateColumn, to.AddDate(0, 0, 1).Format(dateLayout))
		}
		for _, name := range panel.Filters {
			value := strings.TrimSpace(query.Filters[name])
			field, ok := byColumn[name]
			if value == "" || !ok || !has(name) {
				continue
			}
			q = q.WhereEq(name, filterValue(field, value))
		}

		return q
	}

	if summary.Count, err = filtered().Count(ctx); err != nil {
		return Summary{}, nil, err
	}
	for _, name := range sums {
		total, err := filtered().Sum[float64](ctx, name)
		if err != nil {
			return Summary{}, nil, err
		}
		summary.Totals = append(summary.Totals, Total{Column: name, Label: byColumn[name].Label, Value: total})
	}

	if group := panel.GroupBy; group != "" && has(group) && slices.Contains(groupable, byColumn[group].Type) {
		summary.GroupBy, summary.GroupLabel = group, byColumn[group].Label
		if summary.Groups, err = s.groups(ctx, filtered(), byColumn[group], sums); err != nil {
			return Summary{}, nil, err
		}
	}

	for _, name := range panel.Filters {
		field, ok := byColumn[name]
		if !ok || !has(name) || !slices.Contains(groupable, field.Type) {
			continue
		}
		filter := Filter{Column: name, Label: field.Label, Type: field.Type, Options: []Option{}}
		if field.Type == Relation {
			if filter.Options, err = Options(ctx, field); err != nil {
				return Summary{}, nil, err
			}
		}
		summary.Filters = append(summary.Filters, filter)
	}

	return summary, nil, nil
}

// filterValue is what a filter compares the column with: booleans arrive as 1
// or 0 and relations as the id of the row.
func filterValue(field models.BreadField, value string) any {
	switch field.Type {
	case Boolean:
		return value == "1" || value == "true"
	case Relation:
		if id, err := strconv.ParseInt(value, 10, 64); err == nil {
			return id
		}
	}

	return value
}

// groups breaks the rows of q down by field in one query: how many rows each
// value has and the sum of every column in sums, the biggest groups first.
func (s Spec) groups(ctx context.Context, q *db.Query, field models.BreadField, sums []string) ([]Group, error) {
	dialect := db.From(ctx).Dialect()
	key := dialect.Quote(field.ColumnName)

	columns := []reflect.StructField{
		{Name: "K", Type: reflect.TypeFor[*string](), Tag: `db:"k"`},
		{Name: "N", Type: reflect.TypeFor[int](), Tag: `db:"n"`},
	}
	selects := []string{key + " AS k", "COUNT(*) AS n"}
	for i, name := range sums {
		alias := fmt.Sprintf("s%d", i)
		columns = append(columns, reflect.StructField{Name: strings.ToUpper(alias), Type: reflect.TypeFor[*float64](), Tag: reflect.StructTag(`db:"` + alias + `"`)})
		selects = append(selects, "SUM("+dialect.Quote(name)+") AS "+alias)
	}

	rows := reflect.New(reflect.SliceOf(reflect.StructOf(columns)))
	err := q.SelectRaw(strings.Join(selects, ", ")).GroupBy(field.ColumnName).OrderByRaw("n DESC").Limit(groupLimit).GetInto(ctx, rows.Interface())
	if err != nil {
		return nil, err
	}

	out := make([]Group, rows.Elem().Len())
	for i := range out {
		row := rows.Elem().Index(i)
		group := Group{Count: int(row.Field(1).Int()), Totals: make([]float64, len(sums))}
		if k := row.Field(0); !k.IsNil() {
			group.Label = k.Elem().String()
		} else {
			group.Label = panelNoValue
		}
		for j := range sums {
			if v := row.Field(2 + j); !v.IsNil() {
				group.Totals[j] = v.Elem().Float()
			}
		}
		out[i] = group
	}

	return out, s.nameGroups(ctx, out, field)
}

// nameGroups swaps the raw value of each group for what a person reads: the
// title of the row a relation points at, or Sí and No.
func (s Spec) nameGroups(ctx context.Context, groups []Group, field models.BreadField) error {
	switch field.Type {
	case Boolean:
		for i, group := range groups {
			switch group.Label {
			case "1":
				groups[i].Label = "Sí"
			case "0":
				groups[i].Label = "No"
			}
		}
	case Relation:
		if field.RelationTable == nil || field.RelationLabel == nil {
			return nil
		}

		var ids []int64
		for _, group := range groups {
			if id, err := strconv.ParseInt(group.Label, 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			return nil
		}

		related, err := read(ctx, db.Table(*field.RelationTable).WhereIn("id", ids),
			[]column{{name: "id", kind: asInt}, {name: *field.RelationLabel, kind: asString}})
		if err != nil {
			return err
		}
		names := map[string]string{}
		for _, row := range related {
			names[strconv.FormatInt(row["id"].(int64), 10)], _ = row[*field.RelationLabel].(string)
		}
		for i, group := range groups {
			if name, ok := names[group.Label]; ok {
				groups[i].Label = name
			}
		}
	}

	return nil
}
