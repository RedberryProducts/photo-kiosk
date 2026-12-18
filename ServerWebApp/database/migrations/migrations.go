package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_16_090649_create_photos_table", Run: createPhotosTable},
	{Name: "2026_12_17_170545_create_events_table", Run: createEventsTable},
	{Name: "2026_12_17_202325_add_event_foreign_key_to_photos_table", Run: addEventForeignKeyToPhotosTable},
	{Name: "2026_12_17_000000_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_17_000001_make_user_emails_case_insensitively_unique", Run: makeUserEmailsCaseInsensitivelyUnique},
}
