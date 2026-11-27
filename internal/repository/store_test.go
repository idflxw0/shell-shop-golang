package repository

import (
	"database/sql"
	"testing"
	"testing/fstest"
)

// probeDB returns a test database and removes what the migration tests create, even if they fail.
func probeDB(t *testing.T) *sql.DB {
	t.Helper()
	db := newTestDB(t)
	clean := func() {
		db.Exec(`DROP TABLE IF EXISTS migrate_probe, migrate_probe_half`)
		db.Exec(`DELETE FROM schema_migrations WHERE version LIKE 'zz_test_%'`)
	}
	clean()
	t.Cleanup(clean)
	return db
}

func count(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMigrate_AppliesEachFileOnceInOrder(t *testing.T) {
	db := probeDB(t)
	files := fstest.MapFS{
		// The second file only works if the first one ran before it.
		"zz_test_2_fill.sql":  {Data: []byte(`INSERT INTO migrate_probe VALUES (1)`)},
		"zz_test_1_table.sql": {Data: []byte(`CREATE TABLE migrate_probe (id int)`)},
		"README.txt":          {Data: []byte(`not a migration`)},
		"zz_test_dir":         {Mode: 020000000000}, // a directory
	}

	n, err := Migrate(db, files)
	if err != nil || n != 2 {
		t.Fatalf("first run: applied %d, %v; want 2", n, err)
	}
	if got := count(t, db, `SELECT count(*) FROM migrate_probe`); got != 1 {
		t.Errorf("the rows of the table: %d", got)
	}
	if got := count(t, db, `SELECT count(*) FROM schema_migrations WHERE version LIKE 'zz_test_%'`); got != 2 {
		t.Errorf("both files are recorded: %d", got)
	}

	// Running it again applies nothing: the INSERT is not replayed.
	n, err = Migrate(db, files)
	if err != nil || n != 0 {
		t.Fatalf("second run: applied %d, %v; want 0", n, err)
	}
	if got := count(t, db, `SELECT count(*) FROM migrate_probe`); got != 1 {
		t.Errorf("a second run must not replay a file: %d rows", got)
	}
}

func TestMigrate_AFailedFileIsRolledBackAndNotRecorded(t *testing.T) {
	db := probeDB(t)
	files := fstest.MapFS{
		"zz_test_1_half.sql":  {Data: []byte(`CREATE TABLE migrate_probe_half (id int); THIS IS NOT SQL;`)},
		"zz_test_2_after.sql": {Data: []byte(`CREATE TABLE migrate_probe (id int)`)},
	}

	n, err := Migrate(db, files)
	if err == nil || n != 0 {
		t.Fatalf("applied %d, %v; want an error and nothing applied", n, err)
	}
	if got := count(t, db, `SELECT count(*) FROM information_schema.tables WHERE table_name = 'migrate_probe_half'`); got != 0 {
		t.Error("the part of the file that worked must be rolled back")
	}
	if got := count(t, db, `SELECT count(*) FROM schema_migrations WHERE version LIKE 'zz_test_%'`); got != 0 {
		t.Error("a failed file must not be recorded, so it is retried at the next start")
	}
	if got := count(t, db, `SELECT count(*) FROM information_schema.tables WHERE table_name = 'migrate_probe'`); got != 0 {
		t.Error("the files after a failure are not applied")
	}
}

func TestMigrateEmbedded_IsAlreadyUpToDate(t *testing.T) {
	db := probeDB(t) // newTestDB has applied the real migrations
	n, err := MigrateEmbedded(db)
	if err != nil || n != 0 {
		t.Errorf("a second run on an up-to-date database applied %d, %v", n, err)
	}
	for _, v := range []string{"0001_auth.sql", "0002_catalog.sql", "0003_orders.sql"} {
		if got := count(t, db, `SELECT count(*) FROM schema_migrations WHERE version = $1`, v); got != 1 {
			t.Errorf("%s must be recorded once: %d", v, got)
		}
	}
}
