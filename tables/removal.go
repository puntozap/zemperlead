package tables

import (
	"bytes"
	"context"
	"fmt"
	"go/format"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/validation"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/schemautil"
	"zemperlead/tenancy"
)

// Removal is a column to drop from a table every company has. It loses the data
// in it for good, so the person must type the column's name to confirm.
type Removal struct {
	Table   string `json:"table"`
	Column  string `json:"column"`
	Confirm string `json:"confirm"`
}

// CheckRemoval returns what is wrong with rem before any database is looked at.
func CheckRemoval(rem Removal, common map[string]bool) validation.Errors {
	var errs validation.Errors

	switch {
	case rem.Table == "users" || bread.IsSystem(rem.Table):
		errs.Add("table", "Esa tabla es del sistema y no se cambia desde aquí.")
	case !common[rem.Table]:
		errs.Add("table", "Elige una tabla que exista en todas las empresas.")
	}
	switch {
	case slices.Contains(automatic, rem.Column):
		errs.Add("column", "Esa columna la mantiene el sistema y no se puede quitar.")
	case !columnName.MatchString(rem.Column):
		errs.Add("column", "Elige una columna de la tabla.")
	case rem.Confirm != rem.Column:
		errs.Add("confirm", "Escribe el nombre de la columna para confirmar.")
	}

	return errs
}

// Blockers says why the column can't be dropped in some company, looking at
// every database before any of them is changed. Nothing here is undone once the
// column is gone, so everything that can be known beforehand is checked.
func Blockers(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, rem Removal) ([]string, error) {
	var out []string

	for _, company := range companies {
		conn, err := manager.Open(company)
		if err != nil {
			return nil, err
		}
		cctx := conn.Context(ctx)

		columns, err := schema.Columns(cctx, rem.Table)
		if err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(columns, func(c db.ColumnInfo) bool { return c.Name == rem.Column }) {
			out = append(out, fmt.Sprintf("«%s» no tiene la columna «%s».", company.Name, rem.Column))

			continue
		}

		fields, err := model.Query[models.BreadField]().Get(cctx)
		if err != nil {
			return nil, err
		}
		breads, err := model.Query[models.Bread]().Get(cctx)
		if err != nil {
			return nil, err
		}
		own := map[int64]string{}
		for _, b := range breads {
			own[b.ID] = b.TableName
		}

		for _, f := range fields {
			uses := func(ptr *string) bool { return ptr != nil && *ptr == rem.Column }
			switch {
			case f.RelationTable != nil && *f.RelationTable == rem.Table && (uses(f.RelationLabel) || uses(f.RelationKey)):
				out = append(out, fmt.Sprintf("En «%s», el LEAD de «%s» usa esa columna en su relación «%s»: quítala de ahí primero.", company.Name, own[f.BreadID], f.Label))
			case f.RelationPivot != nil && *f.RelationPivot == rem.Table && (uses(f.RelationKey) || uses(f.RelationPivotKey)):
				out = append(out, fmt.Sprintf("En «%s», la relación «%s» usa esa columna como llave: quítala de ahí primero.", company.Name, f.Label))
			}
		}

		for _, b := range breads {
			if b.TableName != rem.Table {
				continue
			}
			browsed, other := false, false
			for _, f := range fields {
				if f.BreadID != b.ID || !f.InBrowse || bread.IsVirtual(f.Type) {
					continue
				}
				if f.ColumnName == rem.Column {
					browsed = true
				} else {
					other = true
				}
			}
			if browsed && !other {
				out = append(out, fmt.Sprintf("En «%s», el listado del LEAD de «%s» solo muestra esa columna.", company.Name, rem.Table))
			}
		}
	}

	return out, nil
}

// NewRemovalMigration names and renders the migration that drops the column.
// It also takes the column out of the BREADs, in every company where it runs.
func NewRemovalMigration(rem Removal, at time.Time) (Migration, error) {
	m := Migration{
		Name: at.UTC().Format("2006_01_02_150405") + "_drop_" + rem.Column + "_from_" + rem.Table + "_table",
		Func: "drop" + pascal(rem.Column) + "From" + pascal(rem.Table) + "Table",
	}

	var src bytes.Buffer
	fmt.Fprintf(&src, "package tenantmigrations\n\nimport (\n\t\"context\"\n\n\t\"zemperlead/bread\"\n\t\"zemperlead/schemautil\"\n)\n\n")
	fmt.Fprintf(&src, "// %s drops the %q column of %q, made from the superadmin's screen.\n// The data in it is lost: there is nothing to undo it with.\n", m.Func, rem.Column, rem.Table)
	fmt.Fprintf(&src, "func %s(ctx context.Context) error {\n", m.Func)
	fmt.Fprintf(&src, "\tif err := bread.ForgetColumn(ctx, %q, %q); err != nil {\n\t\treturn err\n\t}\n\n", rem.Table, rem.Column)
	fmt.Fprintf(&src, "\treturn schemautil.DropColumn(ctx, %q, %q)\n}\n", rem.Table, rem.Column)

	code, err := format.Source(src.Bytes())
	if err != nil {
		return Migration{}, fmt.Errorf("tables: el código generado no es válido: %w", err)
	}
	m.Code = code

	return m, nil
}

// ApplyRemoval drops the column in every company, one after the other. A drop
// can't be undone, so a failure leaves the companies already done as they are;
// done says how many that was, and the migration must still be written so that
// `tenant:migrate` finishes the rest.
func ApplyRemoval(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, rem Removal, name string) (done int, err error) {
	return applyForward(ctx, manager, companies, name, func(ctx context.Context) error {
		if err := bread.ForgetColumn(ctx, rem.Table, rem.Column); err != nil {
			return err
		}

		return schemautil.DropColumn(ctx, rem.Table, rem.Column)
	})
}

// Joined lists blockers in one sentence.
func Joined(blockers []string) string { return strings.Join(blockers, " ") }
