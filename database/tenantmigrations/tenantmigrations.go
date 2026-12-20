// Package tenantmigrations holds the migrations that run on every tenant's
// own database. The central database uses package migrations.
package tenantmigrations

import (
	"go.laravel.com/db"

	"zemperlead/database/migrations"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: migrations.CreateUsersTable},
	{Name: "0001_01_01_000001_create_roles_table", Run: createRolesTable},
	{Name: "0001_01_01_000002_create_permissions_table", Run: createPermissionsTable},
	{Name: "0001_01_01_000003_add_role_id_to_users_table", Run: addRoleIDToUsersTable},
	{Name: "0001_01_01_000004_seed_default_roles", Run: seedDefaultRoles},
	{Name: "0001_01_01_000005_create_menu_items_table", Run: createMenuItemsTable},
	{Name: "0001_01_01_000006_seed_default_menu", Run: seedDefaultMenu},
	{Name: "0001_01_01_000007_add_color_to_menu_items_table", Run: addColorToMenuItems},
	{Name: "0001_01_01_000008_dashboard_follows_brand", Run: dashboardFollowsBrand},
	{Name: "0001_01_01_000009_add_users_to_tenants", Run: addUsersToTenants},
	{Name: "0001_01_01_000010_create_user_roles_table", Run: createUserRolesTable},
	{Name: "0001_01_01_000011_create_bread_tables", Run: createBreadTables},
	{Name: "0001_01_01_000013_add_relations_to_bread_fields", Run: addRelationsToBreadFields},
	{Name: "0001_01_01_000016_create_chat_messages_table", Run: createChatMessagesTable},
	{Name: "0001_01_01_000017_grant_chat_permissions", Run: grantChatPermissions},
	{Name: "0001_01_01_000018_add_panel_to_breads", Run: addPanelToBreads},
	{Name: "0001_01_01_000019_add_model_and_controller_to_breads", Run: addModelAndControllerToBreads},
	{Name: "2026_12_17_110154_create_clients_table", Run: createClientsTable},
	{Name: "2026_12_17_121455_create_professions_table", Run: createProfessionsTable},
	{Name: "2026_12_17_122327_add_clients_id_to_clients_table", Run: addClientsIdToClientsTable},
	{Name: "2026_12_17_122633_add_client_id_to_professions_table", Run: addClientIdToProfessionsTable},
	{Name: "2026_12_17_124835_drop_client_id_from_professions_table", Run: dropClientIdFromProfessionsTable},
	{Name: "2026_12_17_124943_drop_clients_id_from_clients_table", Run: dropClientsIdFromClientsTable},
	{Name: "2026_12_17_131811_add_client_id_to_professions_table", Run: addClientIdToProfessionsTable2},
	{Name: "2026_12_17_133517_drop_client_id_from_professions_table", Run: dropClientIdFromProfessionsTable2},
	{Name: "2026_12_17_133616_add_profession_id_to_clients_table", Run: addProfessionIdToClientsTable},
	{Name: "2026_12_17_192653_add_birthdate_to_clients_table", Run: addBirthdateToClientsTable},
	{Name: "2026_12_17_195722_add_casado_to_clients_table", Run: addCasadoToClientsTable},
}
