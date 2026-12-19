package history

import (
	"database/sql"
	"errors"
	"io/fs"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
)

// DatabaseFile is the name of the database in the folder of Open.
const DatabaseFile = "history.db"

// SchemaVersion is the version of the schema this qfiles writes: the number of its migrations.
func SchemaVersion() int {
	entries, _ := fs.ReadDir(scripts, "migrations")
	return len(entries)
}

// StoredSchema is the version of the schema of the database in dir as it is now, 0 where there is none or
// only a damaged one. It reads only and never migrates.
func StoredSchema(dir string) (int, error) {
	path := filepath.ToSlash(filepath.Join(dir, DatabaseFile))
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // a drive would else be read as the host of the address
	}
	dsn := (&url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro&_pragma=busy_timeout(5000)"}).String()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }()
	// Without the table the database is empty: it has applied no migration.
	var n int
	err = db.QueryRow(`SELECT CASE WHEN EXISTS (SELECT 1 FROM sqlite_master WHERE name = 'schema_migrations')
		THEN (SELECT count(*) FROM schema_migrations) ELSE 0 END`).Scan(&n)
	if unusable(err) {
		return 0, nil
	}
	return n, err
}

// unusable reports a database that is missing or that this qfiles cannot read either: SQLITE_CANTOPEN, SQLITE_CORRUPT
// and SQLITE_NOTADB. It counts as none, because a damaged history must not block the way back to another release.
func unusable(err error) bool {
	var coded interface{ Code() int }
	return errors.As(err, &coded) && slices.Contains([]int{14, 11, 26}, coded.Code()&0xff)
}
