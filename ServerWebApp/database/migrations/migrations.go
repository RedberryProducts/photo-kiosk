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
	{Name: "2026_12_18_120000_create_guests_and_photo_faces_tables", Run: createGuestsAndPhotoFacesTables},
	{Name: "2026_12_18_140000_add_recognized_at_to_photos_table", Run: addRecognizedAtToPhotosTable},
	{Name: "2026_12_21_000000_add_deleted_at_to_kiosks_table", Run: addDeletedAtToKiosksTable},
	{Name: "2026_12_22_000000_add_public_gallery_columns", Run: addPublicGalleryColumns},
	{Name: "2026_12_22_120000_number_earlier_visits", Run: numberEarlierVisits},
	{Name: "2026_12_22_130000_create_guest_merges_table", Run: createGuestMergesTable},
	{Name: "2026_12_22_140000_add_recognition_requeues_to_photos_table", Run: addRecognitionRequeuesToPhotosTable},
	{Name: "2026_12_23_100000_add_searched_roast_to_photo_sessions_table", Run: addSearchedRoastToPhotoSessionsTable},
	{Name: "2026_12_24_100000_add_damage_to_photo_sessions_table", Run: addDamageToPhotoSessionsTable},
	{Name: "2026_12_24_110000_add_is_main_to_events_table", Run: addIsMainToEventsTable},
	{Name: "2026_12_24_110000_add_printing_disabled_to_kiosks_table", Run: addPrintingDisabledToKiosksTable},
}
