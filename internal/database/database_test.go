package database

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"spider-bot/internal/config"
)

// TestAdaptSchemaDialects proves the migration set is portable: the same DDL
// must not reach PostgreSQL with SQLite-only syntax.
func TestAdaptSchemaDialects(t *testing.T) {
	stmt := `CREATE TABLE IF NOT EXISTS audit_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		action VARCHAR(100) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`

	isSQLite = true
	sqliteStmt := adaptSchema(stmt)
	if !strings.Contains(sqliteStmt, "INTEGER PRIMARY KEY AUTOINCREMENT") {
		t.Fatalf("sqlite DDL lost AUTOINCREMENT: %s", sqliteStmt)
	}

	isSQLite = false
	pgStmt := adaptSchema(stmt)
	if strings.Contains(pgStmt, "AUTOINCREMENT") {
		t.Fatalf("postgres DDL still contains AUTOINCREMENT: %s", pgStmt)
	}
	if !strings.Contains(pgStmt, "BIGSERIAL PRIMARY KEY") {
		t.Fatalf("postgres DDL missing BIGSERIAL: %s", pgStmt)
	}
}

// TestMigrationsAreDialectSafe scans the real migration set for constructs that
// break PostgreSQL.
func TestMigrationsAreDialectSafe(t *testing.T) {
	path := filepath.Join(".", "database.go")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("cannot read %s: %v", path, err)
	}
	if strings.Contains(string(src), "datetime('now')") {
		t.Fatal("database.go still contains SQLite-only datetime('now')")
	}
}

// TestSeedDefaultAdminIsIdempotent is the regression test for the bug that
// wiped the users table (and the admin UUID) on every boot.
func TestSeedDefaultAdminIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{
		DBDriver:   "sqlite",
		SQLitePath: filepath.Join(dir, "test.db"),
	}

	if err := ConnectPostgres(cfg); err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() {
		if DB != nil {
			_ = DB.Close()
			DB = nil
		}
	}()

	AutoMigrate()

	SeedDefaultAdmin()
	var firstID string
	if err := DB.QueryRow("SELECT id FROM users WHERE username = 'admin'").Scan(&firstID); err != nil {
		t.Fatalf("admin not created: %v", err)
	}

	// Simulate a restart: the seeder runs again against the same database.
	SeedDefaultAdmin()

	var count int
	if err := DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected exactly 1 user after two seeds, got %d", count)
	}

	var secondID string
	if err := DB.QueryRow("SELECT id FROM users WHERE username = 'admin'").Scan(&secondID); err != nil {
		t.Fatalf("admin lookup after reseed: %v", err)
	}
	if firstID != secondID {
		t.Fatalf("admin UUID changed across restart: %s -> %s", firstID, secondID)
	}
}

// TestUserScopedRecordsSurviveReseed guards the symptom: records keyed by the
// admin's user_id must stay attributable after a restart.
func TestUserScopedRecordsSurviveReseed(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{
		DBDriver:   "sqlite",
		SQLitePath: filepath.Join(dir, "test-records.db"),
	}

	if err := ConnectPostgres(cfg); err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() {
		if DB != nil {
			_ = DB.Close()
			DB = nil
		}
	}()

	AutoMigrate()
	SeedDefaultAdmin()

	var adminID string
	if err := DB.QueryRow("SELECT id FROM users WHERE username = 'admin'").Scan(&adminID); err != nil {
		t.Fatalf("admin lookup: %v", err)
	}

	insert := "INSERT INTO zero_click_campaigns (id, name, target_id, channel, status, user_id, created_at, updated_at) VALUES ('" +
		"11111111-1111-1111-1111-111111111111', 'restart test', '22222222-2222-2222-2222-222222222222', 'line', 'active', '" +
		adminID + "', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)"
	if _, err := DB.Exec(insert); err != nil {
		t.Fatalf("insert campaign: %v", err)
	}

	SeedDefaultAdmin() // restart

	var visible int
	if err := DB.QueryRow("SELECT COUNT(*) FROM zero_click_campaigns WHERE user_id = '" + adminID + "'").Scan(&visible); err != nil {
		t.Fatalf("count campaigns: %v", err)
	}
	if visible != 1 {
		t.Fatalf("campaign disappeared after restart: visible=%d", visible)
	}
}

// TestAdaptSchemaPostgresTypes proves the DDL our code emits is valid on
// PostgreSQL and matches the deployed UUID schema.
func TestAdaptSchemaPostgresTypes(t *testing.T) {
	isSQLite = false
	defer func() { isSQLite = true }()

	got := adaptSchema(`CREATE TABLE IF NOT EXISTS demo (
		id TEXT PRIMARY KEY,
		campaign_id TEXT REFERENCES campaigns(id),
		user_id TEXT REFERENCES users(id),
		description TEXT,
		message TEXT,
		ip_address TEXT NOT NULL,
		latitude DOUBLE NOT NULL
	)`)

	checks := map[string]bool{
		"id UUID PRIMARY KEY":         true,
		"campaign_id UUID REFERENCES": true,
		"user_id UUID REFERENCES":     true,
		"description TEXT":            true,
		"message TEXT":                true,
		"ip_address TEXT":             true,
		"latitude DOUBLE PRECISION":   true,
	}
	for want := range checks {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "DOUBLE NOT NULL") {
		t.Errorf("DOUBLE not converted:\n%s", got)
	}
}
