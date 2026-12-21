package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_16_090649_create_photos_table", Run: createPhotosTable},
	{Name: "2026_12_17_000000_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_17_000001_make_user_emails_case_insensitively_unique", Run: makeUserEmailsCaseInsensitivelyUnique},
	{Name: "2026_12_17_000000_create_kiosks_table", Run: createKiosksTableIfMissing},
	{Name: "2026_12_18_000000_create_kiosks_and_events", Run: createKiosksAndEvents},
	{Name: "2026_12_18_100000_add_photo_sessions", Run: addPhotoSessions},
	{Name: "2026_12_21_000000_add_print_limits", Run: addPrintLimits},
	{Name: "2026_12_21_000100_make_sms_phones_a_list", Run: makeSMSPhonesAList},
}
