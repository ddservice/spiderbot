package database

import "log"

// migrateUserLineProfile adds the columns that hold a LINE account's published profile.
//
// The display name, avatar and status line are visible to the channel already — this simply
// keeps what was read, so the panel can show who a member actually is instead of "LINE User".
func migrateUserLineProfile() {
	if DB == nil {
		return
	}

	columns := []struct {
		name string
		ddl  string
	}{
		{"line_display_name", "ALTER TABLE users ADD COLUMN line_display_name VARCHAR(255)"},
		{"line_avatar_url", "ALTER TABLE users ADD COLUMN line_avatar_url VARCHAR(500)"},
		{"line_status_message", "ALTER TABLE users ADD COLUMN line_status_message VARCHAR(500)"},
		{"line_language", "ALTER TABLE users ADD COLUMN line_language VARCHAR(20)"},
	}

	for _, col := range columns {
		exists := false
		if isSQLite {
			var n int
			if err := DB.QueryRow(
				"SELECT COUNT(*) FROM pragma_table_info('users') WHERE name = ?", col.name,
			).Scan(&n); err == nil {
				exists = n > 0
			}
		} else {
			var n int
			if err := DB.QueryRow(
				`SELECT COUNT(*) FROM information_schema.columns
				 WHERE table_name = 'users' AND column_name = ?`, col.name,
			).Scan(&n); err == nil {
				exists = n > 0
			}
		}
		if exists {
			continue
		}
		if _, err := DB.Exec(col.ddl); err != nil {
			log.Printf("[database] users.%s add error: %v", col.name, err)
		} else {
			log.Printf("[database] users.%s column added", col.name)
		}
	}
}
