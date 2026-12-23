// Package formats knows, for every format that qfiles stores on this device, from which release it can be read and
// what an older release does with data it cannot read. Before a change to an older release it finds what that release
// cannot read of the data stored now.
package formats

import (
	"fmt"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/history"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/release"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// Fate is what a release does with stored data whose format it cannot read.
type Fate int

const (
	// Stays means that the release leaves the data as it is and runs without it.
	Stays Fate = iota + 1
	// Lost means that the release would overwrite or discard the data, or cannot start with it.
	Lost
)

// Row is one released version of a stored format.
type Row struct {
	// Format names what holds the data: a file relative to the folder of qfiles, the shared collection of snippets, or a
	// part of the vault.
	Format  string
	Version int
	// Holds is what a person knows the data as.
	Holds string
	// From is the first release that reads this version.
	From string
	// Older is what the releases before From do with it.
	Older Fate
}

// Finding is stored data that a release cannot read.
type Finding struct {
	Row
	// Stored is the version the data has now, which an older Row may stand for.
	Stored int
}

// Report is what a release cannot read of the stored data.
type Report struct {
	// Stays are the findings whose data stays on the disk while the release runs without it.
	Stays []Finding
	// Lost are the findings whose data the release would lose.
	Lost []Finding
}

const (
	vaultDocument = "vault document"
	vaultPrefix   = "vault "
	recoveryFiles = "local/unsaved"
	historyFile   = "local/" + history.DatabaseFile
	accountsFile  = "local/accounts.yaml"
)

// current lists every format this qfiles writes with its version.
func current() map[string]int {
	out := store.Formats()
	out[historyFile] = history.SchemaVersion()
	out[vaultDocument] = vault.SchemaVersion()
	for _, k := range vault.Kinds {
		out[vaultPrefix+string(k)] = 1
	}
	out[recoveryFiles] = recovery.FormatVersion
	out[store.SnippetsName] = snippets.Version
	return out
}

// stored lists the formats that hold data in the folder dir, with their versions.
func stored(dir string) (map[string]int, error) {
	out := store.Stored(dir)
	n, err := history.StoredSchema(store.LocalDir(dir))
	if err != nil {
		return nil, fmt.Errorf("read the schema of the history: %w", err)
	}
	if n > 0 {
		out[historyFile] = n
	}
	if v, ok := store.StoredSnippets(dir); ok {
		out[store.SnippetsName] = v
	}
	// shortcut: the vault and the files of unsaved changes count as present at their current version, because
	// whether they hold anything is known only by reading them. Revisit once such a format gets a version a release reads
	// later than the first one.
	out[vaultDocument] = vault.SchemaVersion()
	out[recoveryFiles] = recovery.FormatVersion
	for _, k := range vault.Kinds {
		// Tokens of Git accounts are the only entries of this kind, and an account is written beside each.
		if k != vault.GitToken || out[accountsFile] > 0 {
			out[vaultPrefix+string(k)] = 1
		}
	}
	return out, nil
}

// Check finds what the release target cannot read of the data in the folder dir. A release at or after the first one
// that reads a format reads all stored versions of it that are not newer.
func Check(dir, target string) (Report, error) {
	have, err := stored(dir)
	if err != nil {
		return Report{}, err
	}
	return check(Known, have, target), nil
}

func check(rows []Row, have map[string]int, target string) Report {
	var out Report
	for _, row := range rows {
		version, present := have[row.Format]
		if !present || reader(rows, row.Format, version) != row || release.Compare(target, row.From) >= 0 {
			continue
		}
		finding := Finding{Row: row, Stored: version}
		if row.Older == Lost {
			out.Lost = append(out.Lost, finding)
		} else {
			out.Stays = append(out.Stays, finding)
		}
	}
	return out
}

// reader is the row of the first version of format that reads data of the given version, or the newest row where the
// data is newer than every row. Rows of a format ascend.
func reader(rows []Row, format string, version int) Row {
	var found Row
	for _, r := range rows {
		if r.Format == format && (found.Format == "" || found.Version < version) {
			found = r
		}
	}
	return found
}
