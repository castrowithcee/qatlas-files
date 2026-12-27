package store

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Location is fsys.Location as the files write it; either converts to the other. A path relative to the home of
// the user keeps its "~".
type Location struct {
	Host string `yaml:"host,omitempty"`
	Path string `yaml:"path"`
}

var _ = fsys.Location(Location{})

// Kind says what a favorite names.
type Kind string

// The kinds of a favorite.
const (
	Folder     Kind = "folder"
	SingleFile Kind = "file"
)

// Favorite is a bookmark of a file or a folder.
type Favorite struct {
	Location `yaml:",inline"`
	Kind     Kind     `yaml:"kind"`
	Name     string   `yaml:"name,omitempty"`
	Tags     []string `yaml:"tags,omitempty"`
}

// Favorites are the bookmarks in the order the person gave them.
type Favorites struct {
	Favorites []Favorite `yaml:"favorites"`
}

// Project is a pinned folder someone works in.
type Project struct {
	Location `yaml:",inline"`
	Name     string `yaml:"name,omitempty"`
}

// Projects are the pinned projects in the order the person gave them.
type Projects struct {
	Projects []Project `yaml:"projects"`
}

// Tab is a pinned tab, which opens with every start.
type Tab struct {
	Location `yaml:",inline"`
	// Kind is what the tab shows of the place, such as folder, editor or project.
	Kind string `yaml:"kind"`
}

// Tabs are the pinned tabs from left to right.
type Tabs struct {
	Tabs []Tab `yaml:"tabs"`
}

// Key is what can be told of an SSH key in the vault without opening it. The private half is never here.
type Key struct {
	// ID is that of the entry in the vault.
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
	// Public is the line for authorized_keys.
	Public string `yaml:"public"`
	// Hosts are those the key is for. Without one it is for every host, but only while the vault is open.
	Hosts []string `yaml:"hosts,omitempty,flow"`
}

// Keys are the SSH keys in the vault.
type Keys struct {
	Keys []Key `yaml:"keys"`
}

// Account is what can be told of an account at a Git host without opening the vault. Its token is never here.
type Account struct {
	// ID is that of the token in the vault.
	ID string `yaml:"id"`
	// Service is the kind of Git host, see accounts.Services.
	Service string `yaml:"service"`
	// Address is where the Git host is, without a slash at the end.
	Address string `yaml:"address"`
	Name    string `yaml:"name"`
}

// Accounts are the accounts at Git hosts in the order the person made them.
type Accounts struct {
	Accounts []Account `yaml:"accounts"`
}

// Config holds the settings of qfiles that a person may use on several devices.
type Config struct {
	// Sudo is how long sudo stays open on a host, or administrator rights on Windows.
	Sudo SudoDuration `yaml:"sudo_duration"`
	// Standard is what a file opens in.
	Standard StandardEditor `yaml:"standard_editor"`
	// Editor is the command line of the external editor; empty is VISUAL, EDITOR or the first one found.
	Editor string `yaml:"editor"`
	// CloneDir is the folder new clones go to.
	CloneDir string `yaml:"clone_dir"`
	// SuggestProjects says once for each project qfiles finds that it can be pinned.
	SuggestProjects bool `yaml:"suggest_projects"`
	// VaultMinutes is how long the vault stays open without use; 0 is until qfiles ends.
	VaultMinutes int `yaml:"vault_lock_minutes"`
	// Programs are offered to open a file with, in this order.
	Programs []Program `yaml:"open_with,omitempty"`
}

// StandardEditor is a word of Config.Standard.
type StandardEditor string

// The editors a file can open in.
const (
	BuiltIn  StandardEditor = "built-in"
	External StandardEditor = "external"
)

// Program opens files outside of qfiles.
type Program struct {
	Name string `yaml:"name"`
	// Command is split at spaces, without a shell. The path of the file follows it.
	Command string `yaml:"command"`
	// Files are patterns for the name of a file, such as *.png. Without one the program takes every file.
	Files []string `yaml:"files,omitempty,flow"`
	// Terminal says that the program needs the terminal of qfiles.
	Terminal bool `yaml:"terminal,omitempty"`
	// ViewOnly says that the program only shows files, so nothing is written back.
	ViewOnly bool `yaml:"view_only,omitempty"`
}

// Takes reports whether p is for a file called name. Upper and lower case count the same.
func (p Program) Takes(name string) bool {
	return len(p.Files) == 0 || slices.ContainsFunc(p.Files, func(pattern string) bool {
		ok, _ := path.Match(strings.ToLower(pattern), strings.ToLower(name))
		return ok
	})
}

// Appearance is the look on this device. The file holds further keys of the interface, which stay untouched.
type Appearance struct {
	Theme    string `yaml:"theme,omitempty"`
	Language string `yaml:"language,omitempty"`
	Icons    string `yaml:"icons,omitempty"`
	// Nil is the default, which is on.
	Pictures *bool `yaml:"pictures,omitempty"`
	Mouse    *bool `yaml:"mouse,omitempty"`
	// RightClick is whether the right button opens the context menu.
	RightClick *bool `yaml:"right_click,omitempty"`
	Footer     int   `yaml:"footer,omitempty"`
}

// FolderView is how folders show on this device.
type FolderView struct {
	// Sort is one of FolderSorts.
	Sort         string `yaml:"sort"`
	Descending   bool   `yaml:"descending"`
	FoldersFirst bool   `yaml:"folders_first"`
	Hidden       bool   `yaml:"hidden"`
	// Columns are some of FolderColumns.
	Columns []string `yaml:"columns,flow"`
	Preview bool     `yaml:"preview"`
	// Archive is the format of the last archive someone made, one of ArchiveFormats or empty.
	Archive string `yaml:"archive,omitempty"`
	// CloneOver is how the last repository from a list was cloned, one of CloneWays or empty.
	CloneOver string `yaml:"clone_over,omitempty"`
}

// FolderSorts and FolderColumns are the words of FolderView, in the order of the interface.
var (
	FolderSorts   = []string{"name", "size", "modified", "type"}
	FolderColumns = []string{"size", "modified", "rights", "owner", "group"}
)

// ArchiveFormats are the words of FolderView.Archive.
var ArchiveFormats = []string{"zip", "tar.gz", "tar.zst"}

// CloneWays are the words of FolderView.CloneOver.
var CloneWays = []string{"ssh", "https"}

// SudoDuration is how long sudo stays open: for minutes, for one operation or until qfiles ends.
type SudoDuration time.Duration

// The durations that are no time.
const (
	EveryOperation SudoDuration = 0
	UntilQuit      SudoDuration = -1
)

// MaxSudoMinutes is the longest time sudo may stay open, one day.
const MaxSudoMinutes = 24 * 60

// Minutes is the duration of n minutes.
func Minutes(n int) SudoDuration { return SudoDuration(time.Duration(n) * time.Minute) }

// InMinutes is the whole minutes of d, 0 where it is no time.
func (d SudoDuration) InMinutes() int { return max(int(time.Duration(d)/time.Minute), 0) }

// Valid reports whether d is one of the two words or whole minutes up to a day.
func (d SudoDuration) Valid() bool {
	return d == UntilQuit || d >= 0 && d <= Minutes(MaxSudoMinutes) && time.Duration(d)%time.Minute == 0
}

// The words of sudo_duration in the file.
const (
	wordEvery = "every-operation"
	wordQuit  = "until-quit"
)

// MarshalYAML writes a word or minutes such as 5m.
func (d SudoDuration) MarshalYAML() (any, error) {
	switch d {
	case EveryOperation:
		return wordEvery, nil
	case UntilQuit:
		return wordQuit, nil
	}
	return fmt.Sprintf("%dm", d.InMinutes()), nil
}

// UnmarshalYAML reads what MarshalYAML writes, and any other duration of whole minutes such as 1h.
func (d *SudoDuration) UnmarshalYAML(node *yaml.Node) error {
	switch node.Value {
	case wordEvery:
		*d = EveryOperation
		return nil
	case wordQuit:
		*d = UntilQuit
		return nil
	}
	parsed, err := time.ParseDuration(node.Value)
	if err != nil || parsed <= 0 || !SudoDuration(parsed).Valid() {
		return at(node, "sudo_duration must be %s, %s or minutes up to a day such as 5m", wordEvery, wordQuit)
	}
	*d = SudoDuration(parsed)
	return nil
}

// UnmarshalYAML reads a favorite and refuses one that names no place.
func (f *Favorite) UnmarshalYAML(node *yaml.Node) error {
	type plain Favorite
	if err := decodeEntry(node, (*plain)(f)); err != nil {
		return err
	}
	if f.Kind == "" {
		f.Kind = Folder
	}
	if f.Kind != Folder && f.Kind != SingleFile {
		return at(child(node, "kind"), "kind must be %s or %s", Folder, SingleFile)
	}
	return f.check(node)
}

// UnmarshalYAML reads a project and refuses one that names no place.
func (p *Project) UnmarshalYAML(node *yaml.Node) error {
	type plain Project
	if err := decodeEntry(node, (*plain)(p)); err != nil {
		return err
	}
	return p.check(node)
}

// UnmarshalYAML reads a pinned tab and refuses one that names no place.
func (t *Tab) UnmarshalYAML(node *yaml.Node) error {
	type plain Tab
	if err := decodeEntry(node, (*plain)(t)); err != nil {
		return err
	}
	if t.Kind == "" {
		t.Kind = string(Folder)
	}
	return t.check(node)
}

func decodeEntry(node *yaml.Node, into any) error {
	if node.Kind != yaml.MappingNode {
		return at(node, "an entry needs a path")
	}
	// A lone ~ is null in YAML, but whoever writes it as a path means the home.
	if path := child(node, "path"); path != nil && path.Tag == "!!null" && path.Value == "~" {
		path.Tag, path.Style = "!!str", yaml.DoubleQuotedStyle
	}
	return node.Decode(into)
}

func (l Location) check(node *yaml.Node) error {
	if l.Path == "" {
		return at(node, "an entry needs a path")
	}
	return nil
}

// UnmarshalYAML reads a program and names the line of one that cannot be used.
func (p *Program) UnmarshalYAML(node *yaml.Node) error {
	type plain Program
	if err := node.Decode((*plain)(p)); err != nil {
		return err
	}
	if err := p.check(); err != nil {
		return at(node, "%w", err)
	}
	return nil
}

func (p Program) check() error {
	if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Command) == "" || hasControl(p.Name+p.Command) {
		return errors.New("open_with needs a name and a command for each program, without control characters")
	}
	for _, pattern := range p.Files {
		if _, err := path.Match(pattern, ""); err != nil {
			return fmt.Errorf("open_with has a pattern that is not valid: %s", pattern)
		}
	}
	return nil
}

// standardFromEditor keeps the choice of version 1, in which a command for the editor made it the standard one.
func standardFromEditor(root *yaml.Node) error {
	if editor := child(root, "editor"); editor != nil && editor.Tag != "!!null" && editor.Value != "" {
		root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "standard_editor"},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: string(External)})
	}
	return nil
}

func hasControl(s string) bool { return strings.ContainsFunc(s, unicode.IsControl) }

// CheckEditor says what is wrong with a command line for Config.Editor.
func CheckEditor(s string) error {
	if hasControl(s) {
		return errors.New("editor holds a control character")
	}
	return nil
}

// CheckCloneDir says what is wrong with a folder for Config.CloneDir.
func CheckCloneDir(s string) error {
	if s != "~" && !strings.HasPrefix(s, "~/") && !strings.HasPrefix(s, "/") || hasControl(s) {
		return errors.New("clone_dir must begin with / or ~/")
	}
	return nil
}

// MaxVaultMinutes is the longest time for Config.VaultMinutes, one day.
const MaxVaultMinutes = 24 * 60

// VaultIdle is Config.VaultMinutes as a duration.
func (c Config) VaultIdle() time.Duration { return time.Duration(c.VaultMinutes) * time.Minute }

// CheckVaultMinutes says what is wrong with n for Config.VaultMinutes.
func CheckVaultMinutes(n int) error {
	if n < 0 || n > MaxVaultMinutes {
		return fmt.Errorf("vault_lock_minutes must be 0 to %d", MaxVaultMinutes)
	}
	return nil
}

var (
	configFormat = format[Config]{
		defaults: func() Config {
			return Config{Sudo: Minutes(5), Standard: BuiltIn, CloneDir: "~/repos", SuggestProjects: true, VaultMinutes: 15}
		},
		check: func(c Config) error {
			if !c.Sudo.Valid() {
				return errors.New("sudo_duration is no valid duration")
			}
			if c.Standard != BuiltIn && c.Standard != External {
				return fmt.Errorf("standard_editor must be %s or %s", BuiltIn, External)
			}
			for _, p := range c.Programs {
				if err := p.check(); err != nil {
					return err
				}
			}
			return errors.Join(CheckEditor(c.Editor), CheckCloneDir(c.CloneDir), CheckVaultMinutes(c.VaultMinutes))
		},
		identity:   []string{"name"},
		migrations: []func(*yaml.Node) error{standardFromEditor},
	}
	favoritesFormat = format[Favorites]{
		defaults: func() Favorites { return Favorites{} },
		check: func(f Favorites) error {
			for _, one := range f.Favorites {
				if one.Path == "" || one.Kind != Folder && one.Kind != SingleFile {
					return errors.New("a favorite needs a path and a kind")
				}
			}
			return nil
		},
		identity: []string{"host", "path"},
	}
	projectsFormat = format[Projects]{
		defaults: func() Projects { return Projects{} },
		check: func(p Projects) error {
			for _, one := range p.Projects {
				if one.Path == "" {
					return errors.New("a project needs a path")
				}
			}
			return nil
		},
		identity: []string{"host", "path"},
	}
	tabsFormat = format[Tabs]{
		defaults: func() Tabs { return Tabs{} },
		check: func(t Tabs) error {
			for _, one := range t.Tabs {
				if one.Path == "" {
					return errors.New("a tab needs a path")
				}
			}
			return nil
		},
		identity: []string{"host", "path", "kind"},
	}
	keysFormat = format[Keys]{
		defaults: func() Keys { return Keys{} },
		check: func(k Keys) error {
			for _, one := range k.Keys {
				if one.ID == "" || one.Public == "" {
					return errors.New("a key needs an id and its public half")
				}
			}
			return nil
		},
		identity: []string{"id"},
	}
	accountsFormat = format[Accounts]{
		defaults: func() Accounts { return Accounts{} },
		check: func(a Accounts) error {
			for _, one := range a.Accounts {
				if one.ID == "" || one.Service == "" || one.Address == "" || one.Name == "" {
					return errors.New("an account needs an id, a service, an address and a name")
				}
			}
			return nil
		},
		identity: []string{"id"},
	}
	appearanceFormat = format[Appearance]{defaults: func() Appearance { return Appearance{} }}
	folderViewFormat = format[FolderView]{
		defaults: func() FolderView {
			return FolderView{Sort: "name", FoldersFirst: true, Columns: []string{"size", "modified", "rights", "owner"}, Preview: true}
		},
		check: func(v FolderView) error {
			if !slices.Contains(FolderSorts, v.Sort) {
				return fmt.Errorf("sort must be one of %s", strings.Join(FolderSorts, ", "))
			}
			for _, c := range v.Columns {
				if !slices.Contains(FolderColumns, c) {
					return fmt.Errorf("columns may hold %s", strings.Join(FolderColumns, ", "))
				}
			}
			if v.Archive != "" && !slices.Contains(ArchiveFormats, v.Archive) {
				return fmt.Errorf("archive must be one of %s", strings.Join(ArchiveFormats, ", "))
			}
			if v.CloneOver != "" && !slices.Contains(CloneWays, v.CloneOver) {
				return fmt.Errorf("clone_over must be one of %s", strings.Join(CloneWays, ", "))
			}
			return nil
		},
	}
)
