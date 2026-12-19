package tui

import (
	"context"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

var (
	// ErrDevelopmentBuild is why a development build cannot change its version.
	ErrDevelopmentBuild = errors.New("a development build cannot change its version")
	// ErrNoNetwork is why the list of versions could not be loaded. The cause is wrapped with it.
	ErrNoNetwork = errors.New("the release server cannot be reached")
)

// VersionEntry is a release in the list of "change version".
type VersionEntry struct {
	Version string
	// Prerelease marks a release candidate, Installed the running version, Older a release older than the running one.
	Prerelease, Installed, Older bool
}

// VersionList is what "change version" offers, newest first.
type VersionList struct {
	Entries []VersionEntry
	// Choose says what a change to an entry means. It looks the release up again, so it may fail like the list.
	Choose func(ctx context.Context, version string) (Change, error)
}

// Unreadable is data that a release cannot read. Format names it and Holds words it in English.
type Unreadable struct{ Format, Holds string }

// Change is what a change to one release means.
type Change struct {
	Installed, Version string
	Older, Prerelease  bool
	// Others counts the other running processes of qfiles, or is negative where they cannot be counted.
	Others int
	// Unreadable stays on the disk, and the release runs without it. Loses is what the release would lose, and the
	// change is refused then.
	Unreadable, Loses []Unreadable
	// Install verifies and installs the release as Release.Install does.
	Install func(context.Context) (unfinished, err error)
}

const (
	actChangeVersion kit.ActionID = "files.version"
	versionGroup                  = "releases"
)

func (s *Shell) changeVersionAction() Action {
	return Action{Action: kit.Action{ID: actChangeVersion, Help: textVersionKey, Explain: textVersionExplain},
		Command: "change version", Aliases: []string{"update version", "version change", "versions", "rollback", "downgrade"},
		Does: kit.CommandDo, Ready: s.needsVersions, Run: func(Tab) tea.Cmd { return s.changeVersion() }}
}

func (s *Shell) needsVersions(Tab) kit.TextID {
	switch {
	case s.opts.ChangeVersion == nil:
		return textVersionDev
	case s.update.busy:
		return textUpdateBusy
	}
	return ""
}

// changeVersion shows the list at once and fills it when the releases are known. Leaving the list ends the search.
func (s *Shell) changeVersion() tea.Cmd {
	if s.update.installed != "" {
		s.Notify(kit.MessageStatus, s.text.Lookup(textUpdated, s.update.installed))
		return nil
	}
	ctx, stop := context.WithCancel(context.Background())
	s.update.busy, s.update.stop = true, stop
	var list VersionList
	return s.Pick(Pick{Screen: "update/versions", Title: textVersionsTitle, Empty: textVersionsLooking,
		Columns: []kit.Column{{Title: textVersionColumn}, {Title: textVersionNote, Dimmed: true}},
		Choose:  func(id kit.ItemID, o *Picker) tea.Cmd { return s.chooseVersion(o, list, string(id)) },
		Done: func() {
			s.update.stop()
			s.update.busy = s.update.installing != ""
		},
		Start: func(o *Picker) tea.Cmd {
			var err error
			return s.Background(func() { list, err = s.opts.ChangeVersion(ctx) }, func() tea.Cmd {
				if o.Showing() {
					s.versionsLoaded(o, &list, err)
				}
				return nil
			})
		}})
}

func (s *Shell) versionsLoaded(o *Picker, list *VersionList, err error) {
	if err == nil {
		items := make([]kit.ListItem, len(list.Entries))
		for i, e := range list.Entries {
			items[i] = kit.ListItem{ID: kit.ItemID(e.Version), Group: versionGroup, Cells: []string{e.Version, s.versionNote(e)}}
		}
		if err = o.Fill([]kit.ListGroup{{Key: versionGroup, Title: s.text.Lookup(textVersionGroup)}}, items); err == nil {
			return
		}
	}
	o.Close()
	s.versionsFailed(err)
}

func (s *Shell) versionNote(e VersionEntry) string {
	var notes []string
	for _, n := range []struct {
		on   bool
		text kit.TextID
	}{{e.Installed, textVersionInstalled}, {e.Prerelease, textVersionPrerelease}, {e.Older && !e.Installed, textVersionOlderNote}} {
		if n.on {
			notes = append(notes, s.text.Lookup(n.text))
		}
	}
	return strings.Join(notes, ", ")
}

func (s *Shell) versionsFailed(err error) {
	switch {
	case errors.Is(err, ErrDevelopmentBuild):
		s.Notify(kit.MessageError, s.text.Lookup(textVersionDev))
	case errors.Is(err, ErrNoNetwork):
		s.failed(textVersionOffline, textVersionNext, err)
	default:
		s.failed(textVersionFailed, textVersionNext, err)
	}
}

// chooseVersion looks up what a change to the entry means and asks, with the list staying open.
func (s *Shell) chooseVersion(o *Picker, list VersionList, version string) tea.Cmd {
	if s.update.looking || list.Choose == nil {
		return nil
	}
	for _, e := range list.Entries {
		if e.Version == version && e.Installed {
			s.Notify(kit.MessageStatus, s.text.Lookup(textVersionRunning, version))
			return nil
		}
	}
	ctx, stop := context.WithCancel(context.Background())
	s.update.looking, s.update.stop = true, stop
	s.Notify(kit.MessageStatus, s.text.Lookup(textVersionLooksAt, version))
	var change Change
	var err error
	return s.Background(func() { change, err = list.Choose(ctx, version) }, func() tea.Cmd {
		s.update.looking = false
		switch {
		case !o.Showing():
		case err != nil:
			o.Close() // a notice of background work waits behind an open list
			s.versionsFailed(err)
		case len(change.Loses) > 0:
			s.refuseChange(change)
		default:
			return s.askChange(o, change)
		}
		return nil
	})
}

func (s *Shell) refuseChange(c Change) {
	s.ask(Prompt{Screen: "update/loses", Title: textVersionsTitle, Question: s.text.Lookup(textVersionRefused, c.Version), Notice: true,
		Details: []string{s.text.Lookup(textVersionLoses, c.Version, s.holds(c.Loses)), s.text.Lookup(textVersionStay, c.Installed)}},
		func(answer) tea.Cmd { return nil })
}

func (s *Shell) askChange(o *Picker, c Change) tea.Cmd {
	then := s.text.Lookup(textUpdateThen)
	if c.Others > 0 {
		then += " " + s.text.Lookup(textUpdateOthers, c.Others)
	}
	var details []string
	if c.Older {
		details = append(details, s.text.Lookup(textVersionOlder, c.Version, c.Installed))
	}
	if c.Prerelease {
		details = append(details, s.text.Lookup(textVersionPre, c.Version))
	}
	if len(c.Unreadable) > 0 {
		details = append(details, s.text.Lookup(textVersionUnreadable, c.Version, s.holds(c.Unreadable), c.Version))
	}
	s.ask(Prompt{Screen: "update/change", Title: textVersionsTitle, Question: s.text.Lookup(textVersionAsk, c.Installed, c.Version),
		Consequence: then, Details: details, Yes: textVersionYes}, func(a answer) tea.Cmd {
		if !a.ok {
			return nil
		}
		o.Close()
		ctx, stop := context.WithCancel(context.Background())
		s.update.busy, s.update.stop = true, stop
		return s.install(ctx, Release{Installed: c.Installed, Version: c.Version, Install: c.Install}, textVersionNext)
	})
	return nil
}

// holds words the data in the language of the interface.
func (s *Shell) holds(all []Unreadable) string {
	german := uiprefs.Language(s.prefs.Language) == i18n.German
	words := make([]string, len(all))
	for i, u := range all {
		words[i] = u.Holds
		if de, ok := holdsGerman[u.Format]; german && ok {
			words[i] = de
		}
	}
	return strings.Join(words, ", ")
}
