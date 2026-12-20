package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_tenants_table", Run: createTenantsTable},
	{Name: "0001_01_01_000004_add_role_id_to_users_table", Run: addRoleIDToUsersTable},
	{Name: "0001_01_01_000005_add_theme_to_tenants_table", Run: addThemeToTenantsTable},
	{Name: "0001_01_01_000006_add_ai_enabled_to_tenants_table", Run: addAIEnabledToTenantsTable},
	{Name: "0001_01_01_000007_add_ai_to_tenants_table", Run: addAIToTenantsTable},
	{Name: "0001_01_01_000008_add_form_columns_to_tenants_table", Run: addFormColumnsToTenantsTable},
}
