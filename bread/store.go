package bread

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"zemperlead/models"
	"zemperlead/rbac"
)

// Spec is a stored BREAD with its fields in order: what the generic handler works from.
type Spec struct {
	Bread  models.Bread
	Fields []models.BreadField
}

// Load finds the BREAD with slug in the tenant of ctx. A missing one is a 404.
func Load(ctx context.Context, slug string) (Spec, error) {
	bread, err := model.Query[models.Bread]().WhereEq("slug", slug).First(ctx)
	if err != nil {
		return Spec{}, err
	}

	return specOf(ctx, bread)
}

// LoadByID is Load for the superadmin's screens, which address a BREAD by id.
func LoadByID(ctx context.Context, id int64) (Spec, error) {
	bread, err := model.Query[models.Bread]().WhereEq("id", id).First(ctx)
	if err != nil {
		return Spec{}, err
	}

	return specOf(ctx, bread)
}

func specOf(ctx context.Context, bread models.Bread) (Spec, error) {
	fields, err := model.Query[models.BreadField]().WhereEq("bread_id", bread.ID).OrderBy("sort_order").Get(ctx)
	if err != nil {
		return Spec{}, err
	}

	return Spec{Bread: bread, Fields: fields}, nil
}

// Definition is the stored BREAD, in the shape the superadmin edits.
func (s Spec) Definition() Definition {
	def := Definition{
		Table: s.Bread.TableName, Slug: s.Bread.Slug, Singular: s.Bread.Singular, Plural: s.Bread.Plural,
		Icon: s.Bread.Icon, Color: s.Bread.Color, SortDesc: s.Bread.SortDesc,
	}
	if s.Bread.TitleColumn != nil {
		def.TitleColumn = *s.Bread.TitleColumn
	}
	if s.Bread.SortColumn != nil {
		def.SortColumn = *s.Bread.SortColumn
	}
	if s.Bread.DateColumn != nil {
		def.DateColumn = *s.Bread.DateColumn
	}
	if s.Bread.Help != nil {
		def.Help = *s.Bread.Help
	}
	def.Panel = s.PanelOf()
	if s.Bread.Model != nil {
		def.Model = *s.Bread.Model
	}
	if s.Bread.Controller != nil {
		def.Controller = *s.Bread.Controller
	}

	for _, f := range s.Fields {
		field := Field{
			Column: f.ColumnName, Label: f.Label, Type: f.Type,
			Browse: f.InBrowse, Read: f.InRead, Edit: f.InEdit, Add: f.InAdd, Required: f.Required,
		}
		if f.RelationTable != nil {
			field.RelationTable = *f.RelationTable
		}
		if f.RelationLabel != nil {
			field.RelationLabel = *f.RelationLabel
		}
		if f.RelationKey != nil {
			field.RelationKey = *f.RelationKey
		}
		if f.RelationPivot != nil {
			field.RelationPivot = *f.RelationPivot
		}
		if f.RelationPivotKey != nil {
			field.RelationPivotKey = *f.RelationPivotKey
		}
		def.Fields = append(def.Fields, field)
	}

	return def
}

// Save stores a validated definition: the BREAD and its fields, the five
// permissions every role gets on it (all of them for the protected role, none
// for the rest), and its entry in the menu.
func Save(ctx context.Context, def Definition) (models.Bread, error) {
	columns, err := schema.Columns(ctx, def.Table)
	if err != nil {
		return models.Bread{}, err
	}

	var bread models.Bread
	err = db.Transaction(ctx, func(ctx context.Context) error {
		bread = models.Bread{
			TableName: def.Table, Slug: def.Slug, Singular: strings.TrimSpace(def.Singular), Plural: strings.TrimSpace(def.Plural),
			Icon: def.Icon, Color: def.Color, TitleColumn: optional(def.TitleColumn), SortColumn: optional(def.SortColumn),
			SortDesc: def.SortDesc, HasTimestamps: hasAll(columns, timestampColumns...),
			DateColumn: optional(def.DateColumn), Panel: storedPanel(def.Panel), Help: optional(strings.TrimSpace(def.Help)),
			Model: optional(def.Model), Controller: optional(def.Controller),
		}
		if err := model.Create(ctx, &bread); err != nil {
			return err
		}
		if err := saveFields(ctx, bread.ID, def.Fields, columns); err != nil {
			return err
		}
		if err := grantPermissions(ctx, bread.Slug); err != nil {
			return err
		}

		return addMenuItem(ctx, bread)
	})

	return bread, err
}

// Update changes how a BREAD looks and which fields it has. Its table and slug
// stay: the slug is the name its permissions are stored under.
func Update(ctx context.Context, bread models.Bread, def Definition) error {
	columns, err := schema.Columns(ctx, bread.TableName)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		values := db.Values{
			"singular": strings.TrimSpace(def.Singular), "plural": strings.TrimSpace(def.Plural),
			"icon": def.Icon, "color": def.Color, "sort_desc": def.SortDesc,
			"title_column": optional(def.TitleColumn), "sort_column": optional(def.SortColumn),
			"has_timestamps": hasAll(columns, timestampColumns...),
			"date_column":    optional(def.DateColumn), "panel": storedPanel(def.Panel), "help": optional(strings.TrimSpace(def.Help)),
			"model": optional(def.Model), "controller": optional(def.Controller),
		}
		if err := model.Update(ctx, &bread, values); err != nil {
			return err
		}
		if _, err := model.Query[models.BreadField]().WhereEq("bread_id", bread.ID).Delete(ctx); err != nil {
			return err
		}
		if err := saveFields(ctx, bread.ID, def.Fields, columns); err != nil {
			return err
		}

		_, err := model.Query[models.MenuItem]().WhereEq("resource", bread.Slug).Update(ctx, db.Values{
			"label": strings.TrimSpace(def.Plural), "icon": def.Icon, "color": def.Color,
		})

		return err
	})
}

// Delete removes a BREAD with its permissions and its menu entry. The table and
// its rows are not touched.
func Delete(ctx context.Context, bread models.Bread) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Permission]().WhereEq("resource", bread.Slug).Delete(ctx); err != nil {
			return err
		}
		if _, err := model.Query[models.MenuItem]().WhereEq("resource", bread.Slug).Delete(ctx); err != nil {
			return err
		}

		_, err := model.Query[models.Bread]().WhereEq("id", bread.ID).Delete(ctx)

		return err
	})
}

func saveFields(ctx context.Context, breadID int64, fields []Field, columns []db.ColumnInfo) error {
	for order, field := range fields {
		stored := models.BreadField{
			BreadID: breadID, ColumnName: field.Column, Label: strings.TrimSpace(field.Label), Type: field.Type,
			InBrowse: field.Browse, InRead: field.Read, InEdit: field.Edit, InAdd: field.Add,
			// Whatever the database refuses to leave empty is required, whatever the form said.
			Required:  field.Required || columnRequired(columns, field.Column),
			SortOrder: order,
		}
		if field.Type == Relation || IsVirtual(field.Type) {
			stored.RelationTable, stored.RelationLabel = optional(field.RelationTable), optional(field.RelationLabel)
		}
		if IsVirtual(field.Type) {
			stored.RelationKey, stored.RelationPivot, stored.RelationPivotKey =
				optional(field.RelationKey), optional(field.RelationPivot), optional(field.RelationPivotKey)
		}
		if err := model.Create(ctx, &stored); err != nil {
			return err
		}
	}

	return nil
}

func columnRequired(columns []db.ColumnInfo, name string) bool {
	i := slices.IndexFunc(columns, func(column db.ColumnInfo) bool { return column.Name == name })

	return i >= 0 && mustBeFilled(columns[i])
}

func grantPermissions(ctx context.Context, slug string) error {
	roles, err := model.Query[models.Role]().Get(ctx)
	if err != nil {
		return err
	}

	for _, role := range roles {
		everything := role.Slug == rbac.ProtectedSlug
		permission := models.Permission{
			RoleID: role.ID, Resource: slug,
			CanBrowse: everything, CanRead: everything, CanEdit: everything, CanAdd: everything, CanDelete: everything,
		}
		if err := model.Create(ctx, &permission); err != nil {
			return err
		}
	}

	return nil
}

// addMenuItem puts the BREAD at the end of the menu's first level, visible to
// whoever may browse it.
func addMenuItem(ctx context.Context, bread models.Bread) error {
	order := 1
	last, err := model.Query[models.MenuItem]().WhereNull("parent_id").OrderByDesc("sort_order").First(ctx)
	if err == nil {
		order = last.SortOrder + 1
	} else if !db.IsNotFound(err) {
		return err
	}

	url := "/b/" + bread.Slug
	slug := bread.Slug

	return model.Create(ctx, &models.MenuItem{
		Label: bread.Plural, Icon: bread.Icon, Color: bread.Color, URL: &url, Resource: &slug, SortOrder: order, Active: true,
	})
}

func hasAll(columns []db.ColumnInfo, names ...string) bool {
	for _, name := range names {
		if !slices.ContainsFunc(columns, func(column db.ColumnInfo) bool { return column.Name == name }) {
			return false
		}
	}

	return true
}

func optional(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}

// Merge adds to def the columns of its table that it leaves out, with nothing
// enabled, so the editor can offer them. The ones with nothing enabled are
// dropped when the definition is saved.
func Merge(ctx context.Context, def Definition) (Definition, error) {
	suggested, err := Suggest(ctx, def.Table)
	if err != nil {
		return def, err
	}

	for _, field := range suggested.Fields {
		if slices.ContainsFunc(def.Fields, func(f Field) bool { return f.Column == field.Column }) {
			continue
		}

		field.Browse, field.Read, field.Edit, field.Add = false, false, false, false
		def.Fields = append(def.Fields, field)
	}

	return def, nil
}

// Used drops the fields with nothing enabled: those are columns the BREAD leaves alone.
func (d Definition) Used() Definition {
	var used []Field
	for _, field := range d.Fields {
		if field.Browse || field.Read || field.Edit || field.Add {
			used = append(used, field)
		}
	}
	d.Fields = used

	return d
}

// Target is a table a relation can use, with what the editor offers to pick from it:
// the columns that can name its rows and the integer columns that can point at another
// table. Only an eligible table can be related to; any can be a pivot.
type Target struct {
	Name     string   `json:"name"`
	Eligible bool     `json:"eligible"`
	Columns  []string `json:"columns"`
	Keys     []string `json:"keys"`
}

// Targets lists the tables of the tenant of ctx a relation can use.
func Targets(ctx context.Context) ([]Target, error) {
	tables, err := Tables(ctx)
	if err != nil {
		return nil, err
	}

	var targets []Target
	for _, table := range tables {
		columns, err := schema.Columns(ctx, table.Name)
		if err != nil {
			return nil, err
		}

		target := Target{Name: table.Name, Eligible: table.Eligible}
		for _, column := range columns {
			if isTextual(column.Type) {
				target.Columns = append(target.Columns, column.Name)
			}
			if isInteger(column.Type) {
				target.Keys = append(target.Keys, column.Name)
			}
		}
		targets = append(targets, target)
	}

	return targets, nil
}

// ForgetTable removes the LEADs of table with their permissions and menu entries,
// for when the table is going to be dropped. It runs with the migration that
// drops it, so a company reaches the same state whether it is migrated now or
// when it is created.
func ForgetTable(ctx context.Context, table string) error {
	breads, err := model.Query[models.Bread]().WhereEq("table_name", table).Get(ctx)
	if err != nil {
		return err
	}

	for _, bread := range breads {
		if _, err := model.Query[models.BreadField]().WhereEq("bread_id", bread.ID).Delete(ctx); err != nil {
			return err
		}
		if err := Delete(ctx, bread); err != nil {
			return err
		}
	}

	return nil
}
