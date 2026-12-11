package database

import "log"

// migrateLineLinkCodes creates the table used to attach a LINE account to an
// existing panel user.
//
// Without it, the only way a user gets a line_id is the auto-registration path in
// the webhook, which creates a brand-new "LINE User" row instead of linking the
// account an operator already logs in with — so reports, which are addressed to
// the campaign owner, never reach the person who set the system up.
func migrateLineLinkCodes() {
	if DB == nil {
		return
	}
	if _, err := DB.Exec(`CREATE TABLE IF NOT EXISTS line_link_codes (
		code TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		line_id TEXT,
		attempts INTEGER NOT NULL DEFAULT 0,
		expires_at TIMESTAMP NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		log.Printf("[database] line_link_codes create error: %v", err)
	}
}
