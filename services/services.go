package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"zemperlead/tables"
	"zemperlead/tenancy"
)

type Services struct {
	Tenancy *tenancy.Manager
	// MigrationsDir is where the migrations of the companies are written when
	// a table is made from the screen. Empty where the source isn't on disk.
	MigrationsDir string
}

func New(env *config.Env, app *laravel.App) Services {
	dir := env.String("TABLES_MIGRATIONS_DIR", "")
	if dir == "" && env.String("APP_ENV", "production") == "local" {
		dir = "database/tenantmigrations"
	}
	if !tables.Writable(dir) {
		dir = ""
	}

	return Services{
		MigrationsDir: dir,
		Tenancy: tenancy.NewManager(
			env.String("DATABASE_URL", ""),
			env.String("TENANCY_DOMAIN", "localhost"),
			env.String("TENANT_DB_PREFIX", "tenant_"),
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
