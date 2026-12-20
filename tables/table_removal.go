package tables

import (
	"bytes"
	"context"
	"fmt"
	"go/format"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/validation"

	"zemperlead/bread"
	"zemperlead/database/tenantmigrations"
	"zemperlead/models"
	"zemperlead/schemautil"
	"zemperlead/tenancy"
)

// TableRemoval is a table to drop from every company. It loses its rows for
// good, so the person must type the table's name to confirm.
type TableRemoval struct {
	Table   string `json:"table"`
	Confirm string `json:"confirm"`
}

// CheckTableRemoval returns what is wrong with rem before any database is looked at.
func CheckTableRemoval(rem TableRemoval, common map[string]bool) validation.Errors {
	var errs validation.Errors

	switch {
	case rem.Table == "users" || bread.IsSystem(rem.Table):
		errs.Add("table", "Esa tabla es del sistema y no se puede eliminar.")
	case !common[rem.Table]:
		errs.Add("table", "Elige una tabla que exista en todas las empresas.")
	case rem.Confirm != rem.Table:
		errs.Add("confirm", "Escribe el nombre de la tabla para confirmar.")
	}

	return errs
}

// TableBlockers says why the table can't be dropped in some company: another
// table has a foreign key to it, or the LEAD of another table reads through it.
// Its own LEAD is not a blocker, it goes with it.
func TableBlockers(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, rem TableRemoval) ([]string, error) {
	var out []string

	for _, company := range companies {
		conn, err := manager.Open(company)
		if err != nil {
			return nil, err
		}
		cctx := conn.Context(ctx)

		list, err := schema.Tables(cctx)
		if err != nil {
			return nil, err
		}
		for _, other := range list {
			if other.Name == rem.Table {
				continue
			}
			keys, err := schema.ForeignKeys(cctx, other.Name)
			if err != nil {
				return nil, err
			}
			if slices.ContainsFunc(keys, func(k db.ForeignKeyInfo) bool { return k.ForeignTable == rem.Table }) {
				out = append(out, fmt.Sprintf("En «%s», la tabla «%s» depende de ella: elimina o cambia esa relación primero.", company.Name, other.Name))
			}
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
			through := (f.RelationTable != nil && *f.RelationTable == rem.Table) || (f.RelationPivot != nil && *f.RelationPivot == rem.Table)
			if through && own[f.BreadID] != rem.Table {
				out = append(out, fmt.Sprintf("En «%s», el LEAD de «%s» usa esa tabla en su relación «%s»: quítala de ahí primero.", company.Name, own[f.BreadID], f.Label))
			}
		}
	}

	return out, nil
}

// NewTableRemovalMigration names and renders the migration that drops the table.
// It also takes the table's LEAD out, in every company where it runs.
func NewTableRemovalMigration(rem TableRemoval, at time.Time) (Migration, error) {
	m := Migration{
		Name: at.UTC().Format("2006_01_02_150405") + "_drop_" + rem.Table + "_table",
		Func: "drop" + pascal(rem.Table) + "Table",
	}

	var src bytes.Buffer
	fmt.Fprintf(&src, "package tenantmigrations\n\nimport (\n\t\"context\"\n\n\t\"zemperlead/bread\"\n\t\"zemperlead/schemautil\"\n)\n\n")
	fmt.Fprintf(&src, "// %s drops the %q table, made from the superadmin's screen.\n// Its rows are lost: there is nothing to undo it with.\n", m.Func, rem.Table)
	fmt.Fprintf(&src, "func %s(ctx context.Context) error {\n", m.Func)
	fmt.Fprintf(&src, "\tif err := bread.ForgetTable(ctx, %q); err != nil {\n\t\treturn err\n\t}\n\n", rem.Table)
	fmt.Fprintf(&src, "\treturn schemautil.DropTable(ctx, %q)\n}\n", rem.Table)

	code, err := format.Source(src.Bytes())
	if err != nil {
		return Migration{}, fmt.Errorf("tables: el código generado no es válido: %w", err)
	}
	m.Code = code

	return m, nil
}

// ApplyTableRemoval drops the table in every company, one after the other, with
// the same care as ApplyRemoval: done says how many were finished.
func ApplyTableRemoval(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, rem TableRemoval, name string) (done int, err error) {
	return applyForward(ctx, manager, companies, name, func(ctx context.Context) error {
		if err := bread.ForgetTable(ctx, rem.Table); err != nil {
			return err
		}

		return schemautil.DropTable(ctx, rem.Table)
	})
}

// applyForward runs a migration that can't be undone in every company.
func applyForward(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, name string, run func(context.Context) error) (done int, err error) {
	all := append(slices.Clone(tenantmigrations.All), db.Migration{Name: name, Run: run})

	for _, company := range companies {
		conn, err := manager.Open(company)
		if err == nil {
			_, err = db.Migrator{DB: conn, Migrations: all}.Migrate(ctx)
		}
		if err != nil {
			return done, fmt.Errorf("en la empresa %q: %w", company.Name, err)
		}
		done++
	}

	return done, nil
}
