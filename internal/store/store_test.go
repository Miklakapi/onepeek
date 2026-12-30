package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func open(t *testing.T, path string) Store {
	t.Helper()
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestPasswordIsSetOnceUntilReset(t *testing.T) {
	db := open(t, filepath.Join(t.TempDir(), "onepeek.db"))

	if err := db.SetUpPassword([]byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := db.SetUpPassword([]byte("second")); !errors.Is(err, ErrPasswordSet) {
		t.Errorf("a second password: %v", err)
	}

	if err := db.ResetPassword(); err != nil {
		t.Fatal(err)
	}
	if err := db.SetUpPassword([]byte("third")); err != nil {
		t.Errorf("after a reset: %v", err)
	}
}

func TestPasswordStaysAfterReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "onepeek.db")
	db := open(t, path)
	if err := db.SetUpPassword([]byte("first")); err != nil {
		t.Fatal(err)
	}
	db.Close()

	hash, err := open(t, path).PasswordHash()
	if err != nil || string(hash) != "first" {
		t.Errorf("PasswordHash() = %q, %v", hash, err)
	}
}

func TestOnlyTheOwnerReadsTheDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "onepeek.db")
	open(t, path)

	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v", info.Mode(), err)
	}
}
