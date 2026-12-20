package bread

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/validation"

	"zemperlead/models"
)

// Panel is what the superadmin sets for the side panel of a screen: the columns
// that are summed, the one the results are broken down by, and the ones they can
// be filtered by. Every name is a column of the BREAD's own table.
type Panel struct {
	Sum     []string `json:"sum"`
	GroupBy string   `json:"group_by"`
	Filters []string `json:"filters"`
}

const (
	helpLimit    = 2000
	maxSums      = 5
	maxFilters   = 4
	panelNoValue = "Sin valor"
)

// groupable are the kinds of column the results can be broken down by or filtered by.
var groupable = []string{Text, Email, Boolean, Relation}

// PanelOf reads the panel the BREAD stores. A panel that can't be read is an empty one.
func (s Spec) PanelOf() Panel {
	var panel Panel
	if s.Bread.Panel != nil {
		_ = json.Unmarshal([]byte(*s.Bread.Panel), &panel)
	}

	return panel
}

// DateColumn is the column that sets the period of the summary: the one the
// superadmin chose, or created_at when the table keeps it, or none.
func (s Spec) DateColumn() string {
	switch {
	case s.Bread.DateColumn != nil && *s.Bread.DateColumn != "":
		return *s.Bread.DateColumn
	case s.Bread.HasTimestamps:
		return "created_at"
	}

	return ""
}

func storedPanel(panel Panel) *string {
	if len(panel.Sum) == 0 && panel.GroupBy == "" && len(panel.Filters) == 0 {
		return nil
	}

	raw, _ := json.Marshal(Panel{Sum: nonNil(panel.Sum), GroupBy: panel.GroupBy, Filters: nonNil(panel.Filters)})
	text := string(raw)

	return &text
}

func nonNil(list []string) []string {
	if list == nil {
		return []string{}
	}

	return list
}

// isDateColumn says whether the database keeps a date or a time in column.
func isDateColumn(column db.ColumnInfo) bool {
	kind := strings.ToLower(column.Type)

	return strings.HasPrefix(kind, "date") || strings.HasPrefix(kind, "timestamp")
}

// checkPanel checks the panel against the columns the BREAD really has. byName
// holds the columns of the table; kinds the kind each field of the BREAD is shown as.
func checkPanel(def Definition, byName map[string]db.ColumnInfo, kinds map[string]string) validation.Errors {
	var invalid validation.Errors

	if def.DateColumn != "" {
		if column, ok := byName[def.DateColumn]; !ok || !isDateColumn(column) {
			invalid.Add("date_column", "Elige una columna de fecha de esta tabla.")
		}
	}

	check := func(key, column string, allowed []string) {
		if kind, ok := kinds[column]; !ok || !slices.Contains(allowed, kind) {
			invalid.Add(key, "«"+column+"» no se puede usar aquí.")
		}
	}

	if len(def.Panel.Sum) > maxSums {
		invalid.Add("panel.sum", "Elige hasta 5 columnas para sumar.")
	}
	for _, column := range def.Panel.Sum {
		check("panel.sum", column, []string{Number, Decimal})
	}
	if def.Panel.GroupBy != "" {
		check("panel.group_by", def.Panel.GroupBy, groupable)
	}
	if len(def.Panel.Filters) > maxFilters {
		invalid.Add("panel.filters", "Elige hasta 4 filtros.")
	}
	for _, column := range def.Panel.Filters {
		check("panel.filters", column, groupable)
	}
	for key, list := range map[string][]string{"panel.sum": def.Panel.Sum, "panel.filters": def.Panel.Filters} {
		if len(slices.Compact(slices.Sorted(slices.Values(list)))) != len(list) {
			invalid.Add(key, "Hay columnas repetidas.")
		}
	}

	if len(strings.TrimSpace(def.Help)) > helpLimit {
		invalid.Add("help", "El texto de ayuda admite hasta 2000 caracteres.")
	}

	return invalid
}

// DateColumns lists the columns of table that hold a date or a time: the ones a
// period can be set by.
func DateColumns(ctx context.Context, table string) ([]string, error) {
	columns, err := schema.Columns(ctx, table)
	if err != nil {
		return nil, err
	}

	out := []string{}
	for _, column := range columns {
		if isDateColumn(column) {
			out = append(out, column.Name)
		}
	}

	return out, nil
}

// ForgetColumn takes column out of the BREADs of table, for when it is going to
// be dropped: its field goes, and so does every setting that named it. It runs
// with the migration that drops the column, so a company reaches the same state
// whether it is migrated now or when it is created.
func ForgetColumn(ctx context.Context, table, column string) error {
	breads, err := model.Query[models.Bread]().WhereEq("table_name", table).Get(ctx)
	if err != nil {
		return err
	}

	for _, bread := range breads {
		if _, err := model.Query[models.BreadField]().WhereEq("bread_id", bread.ID).WhereEq("column_name", column).Delete(ctx); err != nil {
			return err
		}

		values := db.Values{}
		for name, current := range map[string]*string{"title_column": bread.TitleColumn, "sort_column": bread.SortColumn, "date_column": bread.DateColumn} {
			if current != nil && *current == column {
				values[name] = nil
			}
		}

		spec := Spec{Bread: bread}
		panel := spec.PanelOf()
		changed := len(panel.Sum) != len(slices.DeleteFunc(slices.Clone(panel.Sum), func(c string) bool { return c == column })) ||
			len(panel.Filters) != len(slices.DeleteFunc(slices.Clone(panel.Filters), func(c string) bool { return c == column })) ||
			panel.GroupBy == column
		if changed {
			panel.Sum = slices.DeleteFunc(panel.Sum, func(c string) bool { return c == column })
			panel.Filters = slices.DeleteFunc(panel.Filters, func(c string) bool { return c == column })
			if panel.GroupBy == column {
				panel.GroupBy = ""
			}
			values["panel"] = storedPanel(panel)
		}

		if len(values) > 0 {
			if err := model.Update(ctx, &bread, values); err != nil {
				return err
			}
		}
	}

	return nil
}
