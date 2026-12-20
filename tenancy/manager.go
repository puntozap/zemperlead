// Package tenancy gives every tenant a database of its own, on the same server
// as the central database.
package tenancy

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"

	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/model"

	"zemperlead/database/tenantmigrations"
	"zemperlead/models"
)

// maxConnections is per tenant. MySQL needs at least two to migrate.
const maxConnections = 5

type Manager struct {
	centralURL string
	domain     string
	prefix     string

	mu    sync.Mutex
	conns map[string]*db.DB
}

func NewManager(centralURL, domain, prefix string) *Manager {
	return &Manager{centralURL: centralURL, domain: domain, prefix: prefix, conns: map[string]*db.DB{}}
}

// Domain is the base domain: the bare domain is the central site, and
// <slug>.<domain> is a tenant.
func (m *Manager) Domain() string { return m.domain }

// Provision creates a tenant's database, migrates it, and registers the
// tenant. The tenant appears in the registry only once its database is ready.
func (m *Manager) Provision(ctx context.Context, name, slug string) (models.Tenant, error) {
	if !ValidSlug(slug) {
		return models.Tenant{}, fmt.Errorf("el slug %q no es válido: usa minúsculas, números y guiones, empezando por una letra (2 a 31 caracteres)", slug)
	}

	database := m.DatabaseName(slug)
	if !m.ownsDatabase(database) {
		return models.Tenant{}, fmt.Errorf("el nombre de base %q no es válido", database)
	}

	taken, err := model.Query[models.Tenant]().WhereEq("slug", slug).Exists(ctx)
	if err != nil {
		return models.Tenant{}, err
	}
	if taken {
		return models.Tenant{}, fmt.Errorf("ya existe una empresa con el slug %q", slug)
	}

	exists, err := m.DatabaseExists(ctx, database)
	if err != nil {
		return models.Tenant{}, err
	}
	if exists {
		return models.Tenant{}, fmt.Errorf("la base %q ya existe en el servidor", database)
	}

	if err := db.CreateDatabase(ctx, db.Config{URL: m.databaseURL(database)}, mysql.Driver); err != nil {
		return models.Tenant{}, fmt.Errorf("creando la base %q: %w", database, err)
	}

	tenant := models.Tenant{Name: name, Slug: slug, Database: database, Active: true, FormColumns: 1}

	if err := m.migrateAndRegister(ctx, &tenant); err != nil {
		return models.Tenant{}, errors.Join(err, m.DropDatabase(ctx, database))
	}

	return tenant, nil
}

func (m *Manager) migrateAndRegister(ctx context.Context, tenant *models.Tenant) error {
	if _, err := m.Migrate(ctx, *tenant); err != nil {
		return err
	}

	return model.Create(ctx, tenant)
}

// Migrate applies the tenant migrations to a tenant's database and returns how
// many it ran.
func (m *Manager) Migrate(ctx context.Context, tenant models.Tenant) (int, error) {
	conn, err := m.Open(tenant)
	if err != nil {
		return 0, err
	}

	ran, err := db.Migrator{DB: conn, Migrations: tenantmigrations.All}.Migrate(ctx)
	if err != nil {
		return ran, fmt.Errorf("migrando la base %q: %w", tenant.Database, err)
	}

	return ran, nil
}

// Open returns the tenant's connection pool, opening it the first time.
func (m *Manager) Open(tenant models.Tenant) (*db.DB, error) {
	if !m.ownsDatabase(tenant.Database) {
		return nil, fmt.Errorf("la base %q no es una base de empresa", tenant.Database)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if conn, ok := m.conns[tenant.Database]; ok {
		return conn, nil
	}

	conn, err := db.Open(db.Config{URL: m.databaseURL(tenant.Database), MaxConnections: maxConnections, Name: tenant.Slug}, mysql.Driver)
	if err != nil {
		return nil, err
	}
	m.conns[tenant.Database] = conn

	return conn, nil
}

// DatabaseExists reports whether the server has a database called name.
func (m *Manager) DatabaseExists(ctx context.Context, name string) (bool, error) {
	server, err := db.Open(db.Config{URL: m.serverURL(), MaxConnections: 1}, mysql.Driver)
	if err != nil {
		return false, err
	}
	defer server.Close()

	var found int
	err = server.QueryRowContext(ctx, "select count(*) from information_schema.schemata where schema_name = ?", name).Scan(&found)

	return found > 0, err
}

// DropDatabase deletes a tenant database. It refuses any name that doesn't
// belong to a tenant, so it can never drop the central database.
func (m *Manager) DropDatabase(ctx context.Context, name string) error {
	if !m.ownsDatabase(name) {
		return fmt.Errorf("la base %q no es una base de empresa: no se elimina", name)
	}

	m.mu.Lock()
	if conn, ok := m.conns[name]; ok {
		_ = conn.Close()
		delete(m.conns, name)
	}
	m.mu.Unlock()

	server, err := db.Open(db.Config{URL: m.serverURL(), MaxConnections: 1}, mysql.Driver)
	if err != nil {
		return err
	}
	defer server.Close()

	_, err = server.ExecContext(ctx, "drop database if exists `"+name+"`")

	return err
}

// Close closes every tenant connection pool.
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, conn := range m.conns {
		_ = conn.Close()
		delete(m.conns, name)
	}
}

func (m *Manager) databaseURL(database string) string {
	return m.withPath("/" + database)
}

func (m *Manager) serverURL() string {
	return m.withPath("/")
}

func (m *Manager) withPath(path string) string {
	u, err := url.Parse(m.centralURL)
	if err != nil {
		return ""
	}
	u.Path = path

	return u.String()
}
