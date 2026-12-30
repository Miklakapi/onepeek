// Package store keeps the password of the login. The sessions are kept by weblogin.
package store

import (
	"database/sql"
	_ "embed"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

type Store struct {
	db *sql.DB
}

func Open(path string) (Store, error) {
	if err := makePrivate(path); err != nil {
		return Store{}, fmt.Errorf("database: %w", err)
	}

	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return Store{}, fmt.Errorf("database: %w", err)
	}

	// SQLite has one writer, one connection saves us from "database is locked".
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return Store{}, fmt.Errorf("database %s: %w", path, err)
	}

	return Store{db: db}, nil
}

// The database holds the password hash, so only its owner may read it.
// SQLite gives the files it adds next to it the same permissions.
func makePrivate(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	return file.Chmod(0o600)
}

// DB is where weblogin keeps the sessions.
func (s Store) DB() *sql.DB {
	return s.db
}

func (s Store) Close() error {
	return s.db.Close()
}
