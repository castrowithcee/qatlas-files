package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Release is a release of qfiles that can be installed. Version is empty where qfiles is up to date.
type Release struct {
	Installed, Version string
	Skipped            string
	// Others counts the other running processes of qfiles, or is negative where they cannot be counted.
	Others int
	// Install verifies and installs the release. unfinished is why the new program, although installed, has not brought
	// all its data up to date. Ending the context stops only what has changed nothing yet.
	Install func(context.Context) (unfinished, err error)
}

// installTime is how long the end of the program waits for an installation that has begun to change files.
const installTime = 10 * time.Second

// updating is the state of the update a person asked for.
type updating struct {
	// busy says that a search or an installation runs, or that its question is open. installing names the release
	// while it is installed, and installed once it is.
	busy                  bool
	installing, installed string
	stop                  context.CancelFunc
	// done closes when the installation has ended.
	done chan struct{}
}

func (s *Shell) updateArea() Area {
	return Area{
		Actions: []Action{{Action: Standard(kit.ActionUpdate), Command: "update", Does: kit.CommandDo,
			Ready: s.needsUpdater, Run: func(Tab) tea.Cmd { return s.findUpdate() }}},
		Texts: updateTexts(),
		Work:  s.updateWork,
	}
}

func (s *Shell) needsUpdater(Tab) kit.TextID {
	switch {
	case s.opts.Update == nil:
		return textUpdateDev
	case s.update.busy:
		return textUpdateBusy
	}
	return ""
}

// findUpdate looks for a newer release and asks before it installs one.
func (s *Shell) findUpdate() tea.Cmd {
	if s.update.installed != "" {
		s.Notify(kit.MessageStatus, s.text.Lookup(textUpdated, s.update.installed))
		return nil
	}
	ctx, stop := context.WithCancel(context.Background())
	s.update.busy, s.update.stop = true, stop
	s.Notify(kit.MessageStatus, s.text.Lookup(textUpdateLooks))
	var found Release
	var err error
	return s.Background(func() { found, err = s.opts.Update(ctx) }, func() tea.Cmd {
		switch {
		case err != nil:
			s.update.busy = false
			s.updateFailed(err)
		case found.Version == "":
			s.update.busy = false
			s.Notify(kit.MessageResult, s.text.Lookup(textUpToDate, found.Installed))
		default:
			return s.offerUpdate(ctx, found)
		}
		return nil
	})
}

func (s *Shell) offerUpdate(ctx context.Context, r Release) tea.Cmd {
	then := s.text.Lookup(textUpdateThen)
	if r.Others > 0 {
		then += " " + s.text.Lookup(textUpdateOthers, r.Others)
	}
	return s.surprise(Prompt{Screen: "update", Title: textUpdateTitle, Question: s.text.Lookup(textUpdateAsk, r.Installed, r.Version), Consequence: then,
		Yes: textUpdateYes}, func(a answer) tea.Cmd {
		if !a.ok {
			s.update.busy = false
			return nil
		}
		return s.install(ctx, r)
	})
}

func (s *Shell) install(ctx context.Context, r Release) tea.Cmd {
	done := make(chan struct{})
	s.update.installing, s.update.done = r.Version, done
	s.Notify(kit.MessageStatus, s.text.Lookup(textUpdateRuns, r.Version))
	var unfinished, err error
	return s.Background(func() {
		defer close(done)
		unfinished, err = r.Install(ctx)
	}, func() tea.Cmd {
		s.update.busy, s.update.installing = false, ""
		if err != nil {
			s.updateFailed(err)
			return nil
		}
		s.update.installed, s.newer = r.Version, ""
		p := Prompt{Screen: "update/done", Title: textUpdateTitle, Question: s.text.Lookup(textUpdated, r.Version), Notice: true}
		if unfinished != nil {
			p.Question, p.Details = s.text.Lookup(textUpdateUnfinished, r.Version), []string{unfinished.Error(), s.text.Lookup(textUpdateMigrate)}
		} else {
			p.Details = []string{s.text.Lookup(textUpdateGoOn)}
		}
		return s.surprise(p, func(answer) tea.Cmd { return nil })
	})
}

func (s *Shell) updateFailed(err error) {
	s.surprise(Prompt{Screen: "update/failed", Title: textUpdateTitle, Question: s.text.Lookup(textUpdateFailed), Notice: true,
		Details: []string{err.Error(), s.text.Lookup(textUpdateNext)}}, func(answer) tea.Cmd { return nil })
}

// surprise shows p like a prompt of background work: it takes no key that was meant for something else.
func (s *Shell) surprise(p Prompt, done func(answer) tea.Cmd) tea.Cmd {
	if a := s.ask(p, done); a != nil {
		a.sudden = true
	}
	return nil
}

// updateWork names the installation that quitting would stop.
func (s *Shell) updateWork() []string {
	if s.update.installing == "" {
		return nil
	}
	return []string{s.text.Lookup(textUpdateRuns, s.update.installing)}
}

// endUpdate stops a search or a download. An installation that has begun to change files comes to its end first.
func (s *Shell) endUpdate() {
	if s.update.stop != nil {
		s.update.stop()
	}
	if s.update.installing == "" {
		return
	}
	select {
	case <-s.update.done:
	case <-time.After(installTime):
	}
}

const (
	textUpdateTitle      kit.TextID = "files.update"
	textUpdateLooks      kit.TextID = "files.update.looks"
	textUpToDate         kit.TextID = "files.update.none"
	textUpdateAsk        kit.TextID = "files.update.ask"
	textUpdateThen       kit.TextID = "files.update.then"
	textUpdateOthers     kit.TextID = "files.update.others"
	textUpdateYes        kit.TextID = "files.update.yes"
	textUpdateRuns       kit.TextID = "files.update.runs"
	textUpdated          kit.TextID = "files.update.done"
	textUpdateGoOn       kit.TextID = "files.update.goon"
	textUpdateUnfinished kit.TextID = "files.update.unfinished"
	textUpdateMigrate    kit.TextID = "files.update.migrate"
	textUpdateFailed     kit.TextID = "files.update.failed"
	textUpdateNext       kit.TextID = "files.update.next"
	textUpdateDev        kit.TextID = "files.update.dev"
	textUpdateBusy       kit.TextID = "files.update.busy"
)

func updateTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textUpdateTitle:      "Update",
			textUpdateLooks:      "Looking for a new version of qfiles.",
			textUpToDate:         "qfiles %s is up to date.",
			textUpdateAsk:        "Update qfiles from %s to %s?",
			textUpdateThen:       "It replaces the program. This qfiles keeps running the old version until you quit.",
			textUpdateOthers:     "So do other qfiles processes: %d.",
			textUpdateYes:        "update",
			textUpdateRuns:       "qfiles %s is being installed.",
			textUpdated:          "qfiles %s is installed and runs from the next start on.",
			textUpdateGoOn:       "You can go on working in this one.",
			textUpdateUnfinished: "qfiles %s is installed, but it has not taken over all data of the old version.",
			textUpdateMigrate:    "Run 'qfiles update migrate' in a shell to retry.",
			textUpdateFailed:     "The update failed.",
			textUpdateNext:       "The installation is unchanged unless the reason says otherwise. Fix the cause, then press {update} again.",
			textUpdateDev:        "A development build cannot update itself. Install a release first.",
			textUpdateBusy:       "An update is already under way.",
		},
		i18n.German: {
			textUpdateTitle:      "Aktualisierung",
			textUpdateLooks:      "Suche nach einer neuen Version von qfiles.",
			textUpToDate:         "qfiles %s ist aktuell.",
			textUpdateAsk:        "qfiles von %s auf %s aktualisieren?",
			textUpdateThen:       "Das Programm wird ersetzt. Dieses qfiles läuft bis zum Beenden mit der alten Version weiter.",
			textUpdateOthers:     "Das gilt auch für weitere Prozesse von qfiles: %d.",
			textUpdateYes:        "Aktualisieren",
			textUpdateRuns:       "qfiles %s wird installiert.",
			textUpdated:          "qfiles %s ist installiert und gilt ab dem nächsten Start.",
			textUpdateGoOn:       "Du kannst hier weiterarbeiten.",
			textUpdateUnfinished: "qfiles %s ist installiert, hat aber nicht alle Daten der alten Version übernommen.",
			textUpdateMigrate:    "Führe 'qfiles update migrate' in einer Shell aus, um es erneut zu versuchen.",
			textUpdateFailed:     "Die Aktualisierung ist fehlgeschlagen.",
			textUpdateNext:       "Die Installation ist unverändert, wenn der Grund nichts anderes sagt. Behebe die Ursache und drücke dann erneut {update}.",
			textUpdateDev:        "Ein Entwicklungsbuild kann sich nicht aktualisieren. Installiere zuerst ein Release.",
			textUpdateBusy:       "Eine Aktualisierung läuft bereits.",
		},
	}
}
