# zemperLEAD

**The missing admin panel for Laravel for Go.** Multi-tenant, with roles and permissions, and LEAD screens generated from your tables.

Pick a database table and zemperLEAD builds its screens: a listing, a detail view, and forms to add and edit. We call that **LEAD** (List, Edit, Add, Delete).

## What's included

- Login and registration
- Multi-tenant: every company gets its own database and subdomain; the superadmin lives on the central site
- Roles and permissions per screen
- Menu builder
- Table builder: create tables, add and drop columns, and drop tables, in every company at once, writing the migration for each change
- LEAD screens with relations, period summaries, and copy between companies
- Per-company theme and form layout
- Per-company AI assistant

Built with Go, [Laravel for Go](https://laravel.com/go/docs), Inertia, React, TypeScript, and Tailwind.

## Requirements

- Go 1.27 or newer
- Node.js and npm
- MySQL 8

## Installation

1. **Create the central database** in MySQL:

   ```sql
   CREATE DATABASE zemperlead CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
   ```

2. **Configure the environment:**

   ```
   cp .env.example .env
   ```

   Then edit `.env`:

   | Variable | What it is |
   | --- | --- |
   | `DATABASE_URL` | The central database, e.g. `mysql://root@127.0.0.1:3306/zemperlead` |
   | `TENANCY_DOMAIN` | The domain companies live under. Use `localhost` locally, so a company called `sol` is at `sol.localhost:8000` |
   | `TENANT_DB_PREFIX` | Prefix for each company's database, `tenant_` by default. The app only opens or drops databases with this prefix |
   | `SUPERADMIN_EMAIL` | The superadmin's email |
   | `SUPERADMIN_PASSWORD` | The superadmin's password, at least 8 characters. Required |

3. **Install the dependencies:**

   ```
   npm install
   ```

4. **Create the tables and the superadmin:**

   ```
   go run . migrate
   go run . db:seed
   ```

5. **Start the app:**

   ```
   npm run dev
   ```

   Open <http://localhost:8000> and sign in with the superadmin you set in `.env`.

## Your first company

From the central site, open **Empresas** and create a company, or use the command line:

```
go run . tenant:create sol --name="Sol" --admin-email=admin@sol.test --admin-password=change-me-please
```

Then sign in at `http://sol.localhost:8000`. Each company is isolated: its users, roles, tables, and LEAD screens live in its own database.

## Building tables and LEAD screens

As the superadmin, open **Base de datos** to create a table. It is created in every company and its migration is written to `database/tenantmigrations`, so commit it and new companies get the same tables. Open **LEAD** to turn a table into screens.

The table builder writes migration files, so it is on by default only when `APP_ENV=local`. In production, set `TABLES_MIGRATIONS_DIR` if you want it enabled.

## Useful commands

```
go test ./...                 # run the tests
go run . tenant:migrate       # run pending migrations on every company
npm run build                 # build the frontend for production
npm run types:check           # typecheck the frontend
```
