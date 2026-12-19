package history

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/sqlite"
)

func TestStoredSchema(t *testing.T) {
	dir := t.TempDir()
	if n, err := StoredSchema(dir); n != 0 || err != nil {
		t.Fatalf("no database: %d, %v", n, err)
	}
	if _, err := os.Stat(filepath.Join(dir, DatabaseFile)); err == nil {
		t.Fatal("looking at a missing database made it")
	}
	// A database of the first release candidates holds only the first migration and must stay so.
	first, err := scripts.ReadFile("migrations/0001_visits.sql")
	if err != nil {
		t.Fatal(err)
	}
	old, err := sqlite.Open(filepath.Join(dir, DatabaseFile), sqlite.Options{Migrations: fstest.MapFS{"0001_visits.sql": {Data: first}}, Label: "history"})
	if err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	if n, err := StoredSchema(dir); n != 1 || err != nil {
		t.Fatalf("first schema: %d, %v", n, err)
	}
	h, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = h.Close() }()
	if n, err := StoredSchema(dir); n != SchemaVersion() || n != 2 || err != nil {
		t.Fatalf("migrated: %d, %v", n, err)
	}
}

func TestStoredSchemaOfAFileThatIsNoDatabase(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, DatabaseFile), []byte("not a database, long enough to be read as a header"), 0o600); err != nil {
		t.Fatal(err)
	}
	if n, err := StoredSchema(dir); n != 0 || err != nil {
		t.Fatalf("a damaged history must not block a change of the release: %d, %v", n, err)
	}
}
