// Package repository handles the PostgreSQL connection, migrations and repositories via database/sql.
package repository

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed all:migrations
var migrationsFS embed.FS

// Open connects to PostgreSQL using the given DSN and returns a ready-to-use
// connection pool. It fails if the database cannot be reached.
func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	// sql.Open does not connect; Ping does, so an unreachable database fails here.
	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db, nil
}

/*
Migrate applies, in filename order, every .sql file in fsys that has not been applied yet.
Applied files are recorded in the schema_migrations table, so running it twice applies nothing the second time.
It returns how many files were applied during this call.
*/

func Migrate(db *sql.DB, fsys fs.FS) (int, error) {
	_, err := db.Exec(
		`CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`)

	if err != nil {
		return 0, err
	}

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return 0, err
	}

	applied := 0

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".sql") {
			continue
		}

		var exists bool
		err := db.QueryRow(
			`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, name).Scan(&exists)

		if err != nil {
			return applied, err
		}
		if exists {
			continue
		}

		// The migration and its record run in one transaction: all or nothing.
		content, err := fs.ReadFile(fsys, name)
		if err != nil {
			return applied, err
		}

		tx, err := db.Begin()
		if err != nil {
			return applied, err
		}

		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			return applied, fmt.Errorf("migration %s: %w", name, err)
		}

		if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES ($1)`, name); err != nil {
			tx.Rollback()
			return applied, err
		}

		if err := tx.Commit(); err != nil {
			return applied, err
		}

		applied++
	}

	return applied, nil
}

// it applies the migrations that are embedded in the binary.
func MigrateEmbedded(db *sql.DB) (int, error) {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return 0, err
	}
	return Migrate(db, sub)
}
