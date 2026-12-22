package store

import (
	"context"
	"path/filepath"
	"testing"
)

// openTest opens a fresh database in a temp dir.
func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestMigrateIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	for i := 0; i < 2; i++ {
		s, err := Open(path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		var v int
		s.db.QueryRow("PRAGMA user_version").Scan(&v)
		if v != 11 {
			t.Fatalf("user_version = %d, want 11", v)
		}
		s.Close()
	}
}

func TestSchema(t *testing.T) {
	s := openTest(t)
	for _, table := range []string{"machines", "sessions", "events", "factory"} {
		var n int
		err := s.db.QueryRowContext(context.Background(),
			"SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&n)
		if err != nil || n != 1 {
			t.Fatalf("table %s missing (%v)", table, err)
		}
	}
	var fk int
	s.db.QueryRow("PRAGMA foreign_keys").Scan(&fk)
	if fk != 1 {
		t.Fatal("foreign keys off")
	}
}

func TestOpenReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	ro, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	if _, err := ro.db.Exec("INSERT INTO machines (name, token_hash, created_at) VALUES ('x', 'h', 0)"); err == nil {
		t.Error("read-only store wrote")
	}
	if _, err := OpenReadOnly(filepath.Join(t.TempDir(), "missing.db")); err == nil {
		t.Error("opened a missing db")
	}
}
