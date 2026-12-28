package formats

// Known is every released version of every stored format, in order of format and version. A new format or a new version
// of one needs its row here, and TestEveryFormatHasItsRow fails without it. From is the first release that reads the
// version, found with `git show <tag>:<file>` at the tags v0.1.0-rc.1 to v0.1.0-rc.3. Older says what the releases before
// it do with the data, read from their code at those tags:
//
//   - YAML files: file.go of rc.1 to rc.3 refuses a version it does not know (*NewerError), starts with the defaults and
//     never writes the file. A file it does not know at all, such as tabs.yaml in rc.1 and rc.2, it never opens.
//   - history.db: the migrations of the kit (v0.48.0 for rc.1 and rc.2) refuse a schema newer than they know without
//     changing it, and main.go of rc.2 starts without the history and says why.
//   - vault: rc.1 and rc.2 keep an entry of a kind they do not know when they write the document back, and leave such a
//     waiting entry waiting (read in entry.go).
//   - unsaved changes: read() of rc.1 to rc.3 refuses a file of another format and leaves it on the disk.
//
// The transition log and the keys of the vault are formats of the kit and did not change between these tags.
var Known = []Row{
	{Format: "config.yaml", Version: 2, Holds: "the settings", From: "v0.1.0-rc.1", Older: Stays},
	{Format: "favorites.yaml", Version: 1, Holds: "the favorites", From: "v0.1.0-rc.1", Older: Stays},
	{Format: "projects.yaml", Version: 1, Holds: "the pinned projects", From: "v0.1.0-rc.1", Older: Stays},
	{Format: "tabs.yaml", Version: 1, Holds: "the pinned tabs", From: "v0.1.0-rc.3", Older: Stays},
	{Format: "local/tui.yaml", Version: 1, Holds: "the look of the interface", From: "v0.1.0-rc.1", Older: Stays},
	{Format: "local/folders.yaml", Version: 1, Holds: "how folders show", From: "v0.1.0-rc.1", Older: Stays},
	{Format: "local/suggested.yaml", Version: 1, Holds: "the suggested projects", From: "v0.1.0-rc.1", Older: Stays},
	{Format: "local/keys.yaml", Version: 1, Holds: "the list of SSH keys", From: "v0.1.0-rc.1", Older: Stays},
	{Format: "local/accounts.yaml", Version: 1, Holds: "the Git accounts", From: "v0.1.0-rc.3", Older: Stays},
	{Format: "local/updates.yaml", Version: 1, Holds: "the release left for an older one", From: "v0.1.0-rc.4", Older: Stays},
	{Format: "snippets.yaml", Version: 1, Holds: "the snippets", From: "v0.1.0-rc.4", Older: Stays},

	{Format: "local/history.db", Version: 1, Holds: "the history of visited folders", From: "v0.1.0-rc.1", Older: Stays},
	{Format: "local/history.db", Version: 2, Holds: "the history of visited places", From: "v0.1.0-rc.3", Older: Stays},

	{Format: "vault document", Version: 1, Holds: "the vault", From: "v0.1.0-rc.1", Older: Stays},
	{Format: "vault ssh-key", Version: 1, Holds: "the SSH keys in the vault", From: "v0.1.0-rc.1", Older: Stays},
	{Format: "vault git-token", Version: 1, Holds: "the tokens of Git accounts in the vault", From: "v0.1.0-rc.3", Older: Stays},
	{Format: "vault unsaved-change", Version: 1, Holds: "unsaved text of protected files", From: "v0.1.0-rc.1", Older: Stays},

	{Format: "local/unsaved", Version: 1, Holds: "unsaved changes", From: "v0.1.0-rc.1", Older: Stays},
}
