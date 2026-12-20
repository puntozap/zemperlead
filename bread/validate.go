package bread

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/validation"

	"zemperlead/menu"
	"zemperlead/models"
	"zemperlead/rbac"
)

var (
	slugPattern  = regexp.MustCompile(`^[a-z][a-z0-9-]{1,39}$`)
	colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	// relationName is how a relation that is not a column is called in the record.
	relationName = regexp.MustCompile(`^[a-z][a-z0-9_]{1,39}$`)
)

// Validate checks a definition against the database it describes. Table and
// column names come from the request, so every one of them is looked up in the
// real schema: nothing the superadmin types ever reaches a query unchecked.
// editing is the BREAD being changed, or nil for a new one; its table and slug stay.
func Validate(ctx context.Context, def Definition, editing *models.Bread) (validation.Errors, error) {
	var invalid validation.Errors

	if editing != nil {
		def.Table, def.Slug = editing.TableName, editing.Slug
	} else {
		ok, reason, err := Eligible(ctx, def.Table)
		if err != nil {
			return nil, err
		}
		if !ok {
			invalid.Add("table", reason)
		}

		taken, err := model.Query[models.Bread]().WhereEq("table_name", def.Table).Exists(ctx)
		if err != nil {
			return nil, err
		}
		if taken {
			invalid.Add("table", "Esa tabla ya tiene un LEAD.")
		}

		invalid = append(invalid, checkSlug(ctx, def.Slug)...)
	}

	for key, value := range map[string]string{"singular": def.Singular, "plural": def.Plural} {
		if text := strings.TrimSpace(value); text == "" || len(text) > 60 {
			invalid.Add(key, "Escribe un nombre de hasta 60 caracteres.")
		}
	}
	if !slices.Contains(menu.Icons, def.Icon) {
		invalid.Add("icon", "Elige un ícono de la lista.")
	}
	if def.Color != menu.Brand && !colorPattern.MatchString(def.Color) {
		invalid.Add("color", "Elige un color con el formato #rrggbb, o el de la empresa.")
	}
	if len(invalid) > 0 && editing == nil && len(invalid.Messages("table")) > 0 {
		return invalid, nil
	}

	columns, err := schema.Columns(ctx, def.Table)
	if err != nil {
		return nil, err
	}
	byName := map[string]db.ColumnInfo{}
	for _, column := range columns {
		byName[column.Name] = column
	}

	seen, real := map[string]bool{}, map[string]bool{}
	browsed := false
	for i, field := range def.Fields {
		path := fmt.Sprintf("fields.%d", i)
		column, exists := byName[field.Column]
		virtual := IsVirtual(field.Type)

		switch {
		case virtual:
			if seen[field.Column] {
				invalid.Add(path+".column", "Ese nombre está repetido.")
			} else if !relationName.MatchString(field.Column) || strings.Contains(field.Column, "__") || exists || slices.Contains(timestampColumns, field.Column) || field.Column == "id" {
				invalid.Add(path+".column", "Usa 2 a 40 letras minúsculas, números o guiones bajos, y que no sea el nombre de una columna.")
			}
		case !exists || field.Column == "id" || slices.Contains(timestampColumns, field.Column):
			invalid.Add(path+".column", "Esa columna no se puede usar.")
		case seen[field.Column]:
			invalid.Add(path+".column", "Esa columna está repetida.")
		}
		seen[field.Column] = true
		if !virtual {
			real[field.Column] = true
		}

		if label := strings.TrimSpace(field.Label); label == "" || len(label) > 80 {
			invalid.Add(path+".label", "Escribe un nombre de hasta 80 caracteres.")
		}
		if !virtual && !slices.Contains(Types, field.Type) {
			invalid.Add(path+".type", "Elige un tipo de la lista.")
		}
		if field.Type == Relation {
			invalid = append(invalid, checkRelation(ctx, path, field)...)
		}
		if virtual {
			invalid = append(invalid, checkLink(ctx, path, field)...)
		}
		if field.Browse {
			browsed = true
		}
		if exists && mustBeFilled(column) && !field.Add {
			invalid.Add(path+".add", "La base exige esta columna: debe poder agregarse.")
		}
	}

	if len(def.Fields) == 0 {
		invalid.Add("fields", "Agrega al menos una columna.")
	}
	if !browsed {
		invalid.Add("fields", "Muestra al menos una columna en el listado.")
	}
	for _, column := range columns {
		if column.Name != "id" && !slices.Contains(timestampColumns, column.Name) && mustBeFilled(column) && !seen[column.Name] {
			invalid.Add("fields", "La columna «"+column.Name+"» es obligatoria en la base: agrégala.")
		}
	}

	kinds := map[string]string{}
	for _, field := range def.Fields {
		if !IsVirtual(field.Type) {
			kinds[field.Column] = field.Type
		}
	}
	invalid = append(invalid, checkPanel(def, byName, kinds)...)
	invalid = append(invalid, checkAssociation(def)...)

	for key, column := range map[string]string{"title_column": def.TitleColumn, "sort_column": def.SortColumn} {
		if column != "" && !real[column] && !(key == "sort_column" && column == "id") {
			invalid.Add(key, "Elige una de las columnas de este LEAD.")
		}
	}

	return invalid, nil
}

func checkSlug(ctx context.Context, slug string) validation.Errors {
	var invalid validation.Errors

	reserved := false
	for _, resource := range rbac.Resources {
		reserved = reserved || resource.Key == slug
	}

	switch {
	case !slugPattern.MatchString(slug):
		invalid.Add("slug", "Usa 2 a 40 letras minúsculas, números o guiones, empezando por una letra.")
	case reserved:
		invalid.Add("slug", "Ese nombre está reservado.")
	default:
		if taken, err := model.Query[models.Bread]().WhereEq("slug", slug).Exists(ctx); err != nil || taken {
			invalid.Add("slug", "Ese nombre ya está en uso.")
		}
	}

	return invalid
}

// checkRelation makes sure a relation points at a table that can be opened and
// at a text column that can name its rows.
func checkRelation(ctx context.Context, path string, field Field) validation.Errors {
	var invalid validation.Errors

	ok, _, err := Eligible(ctx, field.RelationTable)
	if err != nil || !ok {
		invalid.Add(path+".relation_table", "Elige una tabla válida para la relación.")

		return invalid
	}

	columns, err := schema.Columns(ctx, field.RelationTable)
	if err != nil {
		invalid.Add(path+".relation_label", "No se pudo leer esa tabla.")

		return invalid
	}
	if !slices.ContainsFunc(columns, func(column db.ColumnInfo) bool {
		return column.Name == field.RelationLabel && isTextual(column.Type)
	}) {
		invalid.Add(path+".relation_label", "Elige una columna de texto de esa tabla.")
	}

	return invalid
}

// checkLink makes sure a relation that is not a column points at tables and
// columns that exist and fit: the related table must be one a BREAD can open and
// have a text column to name its rows, and the columns that join them must be
// integers. A has-one or has-many can't be written, so it can't be edited, added
// or required; a many-to-many needs a pivot table that holds nothing else.
func checkLink(ctx context.Context, path string, field Field) validation.Errors {
	var invalid validation.Errors

	if field.Type != ManyToMany && (field.Edit || field.Add || field.Required) {
		invalid.Add(path+".edit", "Esta relación es de solo lectura.")
	}

	ok, _, err := Eligible(ctx, field.RelationTable)
	if err != nil || !ok {
		invalid.Add(path+".relation_table", "Elige una tabla válida para la relación.")

		return invalid
	}
	related, err := schema.Columns(ctx, field.RelationTable)
	if err != nil {
		invalid.Add(path+".relation_table", "No se pudo leer esa tabla.")

		return invalid
	}
	if !slices.ContainsFunc(related, func(column db.ColumnInfo) bool {
		return column.Name == field.RelationLabel && isTextual(column.Type)
	}) {
		invalid.Add(path+".relation_label", "Elige una columna de texto de esa tabla.")
	}

	if field.Type != ManyToMany {
		if !hasInteger(related, field.RelationKey) || field.RelationKey == "id" {
			invalid.Add(path+".relation_key", "Elige la columna de esa tabla que apunta a esta.")
		}

		return invalid
	}

	tables, err := schema.Tables(ctx)
	if err != nil || slices.Contains(systemTables, field.RelationPivot) || !identifier.MatchString(field.RelationPivot) ||
		!slices.ContainsFunc(tables, func(table db.TableInfo) bool { return table.Name == field.RelationPivot }) {
		invalid.Add(path+".relation_pivot", "Elige una tabla pivote válida.")

		return invalid
	}
	pivot, err := schema.Columns(ctx, field.RelationPivot)
	if err != nil {
		invalid.Add(path+".relation_pivot", "No se pudo leer esa tabla.")

		return invalid
	}
	if !hasInteger(pivot, field.RelationKey) {
		invalid.Add(path+".relation_key", "Elige la columna del pivote que apunta a esta tabla.")
	}
	if !hasInteger(pivot, field.RelationPivotKey) || field.RelationPivotKey == field.RelationKey {
		invalid.Add(path+".relation_pivot_key", "Elige la columna del pivote que apunta a la otra tabla.")
	}
	for _, column := range pivot {
		if column.Name != field.RelationKey && column.Name != field.RelationPivotKey &&
			!slices.Contains(timestampColumns, column.Name) && mustBeFilled(column) {
			invalid.Add(path+".relation_pivot", "El pivote exige la columna «"+column.Name+"», que no se puede llenar.")
		}
	}

	return invalid
}

func hasInteger(columns []db.ColumnInfo, name string) bool {
	return slices.ContainsFunc(columns, func(column db.ColumnInfo) bool { return column.Name == name && isInteger(column.Type) })
}
