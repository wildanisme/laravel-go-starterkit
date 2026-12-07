package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_06_152808_add_status_and_blame_columns_to_users_table", Run: addStatusAndBlameColumnsToUsersTable},
	{Name: "2026_12_06_153026_create_roles_table", Run: createRolesTable},
	{Name: "2026_12_06_153516_create_menus_table", Run: createMenusTable},
	{Name: "2026_12_06_153554_create_permissions_table", Run: createPermissionsTable},
	{Name: "2026_12_06_153607_create_role_pivot_tables", Run: createRolePivotTables},
	{Name: "2026_12_06_153624_create_audit_logs_table", Run: createAuditLogsTable},
	{Name: "2026_12_06_170534_add_impersonator_id_to_audit_logs_table", Run: addImpersonatorIdToAuditLogsTable},
	{Name: "2026_12_07_132408_create_languages_table", Run: createLanguagesTable},
	{Name: "2026_12_07_132411_add_locale_to_users_table", Run: addLocaleToUsersTable},
	{Name: "2026_12_07_132640_create_translations_table", Run: createTranslationsTable},
	{Name: "2026_12_07_140054_add_title_translations_to_menus_table", Run: addTitleTranslationsToMenusTable},
	{Name: "2026_12_07_141405_create_settings_table", Run: createSettingsTable},
	{Name: "2026_12_07_160000_create_public_menu_items_table", Run: createPublicMenuItemsTable},
	{Name: "2026_12_07_170000_create_media_table", Run: createMediaTable},
}
