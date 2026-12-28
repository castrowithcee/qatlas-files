package vault

import (
	"context"
	"errors"
	"io"
	"path"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/sshkeys"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// The actions for SSH keys, beside kit.ActionNew.
const (
	ActImport kit.ActionID = "vault.import"
	ActHosts  kit.ActionID = "vault.hosts"

	fieldName  kit.FieldID = "name"
	fieldFile  kit.FieldID = "file"
	fieldHosts kit.FieldID = "hosts"
)

// maxKeyFile is far more than any private key takes.
const maxKeyFile = 64 << 10

func (d *Door) keyActions() []tui.Action {
	on := func(a kit.Action, command string, priority int, ready func(*page) kit.TextID, run func(*page) tea.Cmd) tui.Action {
		a.Pages = []string{string(Kind)}
		return tui.Action{Action: a, Command: command, Does: kit.CommandDo, Priority: priority,
			Ready: func(t tui.Tab) kit.TextID { return ready(t.(*page)) }, Run: func(t tui.Tab) tea.Cmd { return run(t.(*page)) }}
	}
	letter := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain}
	}
	open := func(*page) kit.TextID { return d.needsOpen() }
	act, info := tui.Standard(kit.ActionNew), tui.Standard(kit.ActionInfo)
	act.Help, act.Explain = textNewKey, textExplainNew
	info.Help, info.Explain = textPublic, textExplainPublic
	create := on(act, "new ssh key", 1, func(*page) kit.TextID {
		if d.needsNone() == "" {
			return ""
		}
		return d.needsOpen()
	}, func(*page) tea.Cmd {
		if d.needsNone() == "" {
			return d.create(nil)
		}
		return d.newKey()
	})
	create.Label = func(tui.Tab) kit.TextID {
		if d.needsNone() == "" {
			return textCreate
		}
		return textNewKey
	}
	public := on(info, "public ssh key", 2, (*page).needsKey, (*page).showPublic)
	hosts := on(letter(ActHosts, "h", textHosts, textExplainHosts), "hosts of ssh key", 3, (*page).needsKey, (*page).askHosts)
	public.OnEntry, hosts.OnEntry = tui.OneEntry, tui.OneEntry
	return []tui.Action{
		create,
		on(letter(ActImport, "I", textImport, textExplainImport), "import ssh key", 2, open, func(*page) tea.Cmd { return d.importKey() }),
		public, hosts,
	}
}

// markedKey is the SSH key under the mark.
func (p *page) markedKey() (store.Key, bool) {
	e, ok := p.marked()
	if !ok || e.Kind != vault.SSHKey {
		return store.Key{}, false
	}
	key, ok := p.keys[e.ID]
	return key, ok
}

func (p *page) needsKey() kit.TextID {
	if reason := p.door.needsOpen(); reason != "" {
		return reason
	}
	if _, ok := p.markedKey(); !ok {
		return textNoKeyMarked
	}
	return ""
}

func (d *Door) hostsField(hosts []string) kit.FormField {
	return kit.FormField{ID: fieldHosts, Kind: kit.FieldText, Label: textHostsField, Hint: textHostsHint, Value: kit.FormValue{Text: strings.Join(hosts, " ")}}
}

// check says what is wrong with the values of a form. Only the hosts may stay empty.
func (d *Door) check(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	wrong := map[kit.FieldID]string{}
	if _, bad := sshkeys.ParseHosts(values[fieldHosts].Text); bad != "" {
		wrong[fieldHosts] = d.lookup(textBadHost, bad)
	}
	for id, problem := range map[kit.FieldID]kit.TextID{fieldName: textNeedsName, fieldFile: textNeedsFile} {
		if v, asked := values[id]; asked && strings.TrimSpace(v.Text) == "" {
			wrong[id] = d.lookup(problem)
		}
	}
	return wrong
}

func (d *Door) newKey() tea.Cmd {
	return d.shell.AskForm(tui.FormPrompt{Screen: "vault/newkey", Title: textNewKey, Yes: textCreateKey, Check: d.check,
		Fields: []kit.FormField{{ID: fieldName, Kind: kit.FieldText, Label: textColumnName}, d.hostsField(nil)},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			hosts, _ := sshkeys.ParseHosts(values[fieldHosts].Text)
			var key store.Key
			return d.work(func() (err error) {
				key, err = d.keys.Generate(strings.TrimSpace(values[fieldName].Text), hosts)
				return err
			}, func(err error) tea.Cmd { return d.keyAdded(key, err) })
		}})
}

// keyAdded shows the public half of a new key, since a host needs that next.
func (d *Door) keyAdded(key store.Key, err error) tea.Cmd {
	if err != nil {
		return d.keyFailed(err)
	}
	cmd := d.showPublic(key)
	if d.page == nil {
		return cmd
	}
	return tea.Batch(cmd, d.page.load())
}

func (d *Door) keyFailed(err error) tea.Cmd {
	text := d.lookup(textFailed, err.Error())
	for kind, id := range map[error]kit.TextID{sshkeys.ErrNoKey: textBadKey, sshkeys.ErrKnown: textKnownKey, fsys.ErrNotExist: textNoFile,
		fsys.ErrPermission: textFileDenied} {
		if errors.Is(err, kind) {
			text = d.lookup(id)
		}
	}
	d.shell.Notify(kit.MessageError, text)
	return nil
}

func (d *Door) importKey() tea.Cmd {
	return d.shell.AskForm(tui.FormPrompt{Screen: "vault/import", Title: textImport, Yes: textImportKey, Check: d.check,
		Fields: []kit.FormField{{ID: fieldFile, Kind: kit.FieldText, Label: textFileField, Hint: textFileHint, Value: kit.FormValue{Text: "~/.ssh/"}}, d.hostsField(nil)},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			hosts, _ := sshkeys.ParseHosts(values[fieldHosts].Text)
			file := fsys.Typed("", strings.TrimSpace(values[fieldFile].Text))
			var text []byte
			return d.work(func() (err error) { text, err = d.readKey(file); return err }, func(err error) tea.Cmd {
				if err != nil {
					return d.keyFailed(err)
				}
				return d.takeKey(path.Base(file), hosts, text, nil)
			})
		}})
}

// readKey reads the file of a private key on this device, which stays as it is.
func (d *Door) readKey(name string) ([]byte, error) {
	ctx := context.Background()
	home, err := d.files.Home(ctx)
	if err != nil {
		return nil, err
	}
	f, err := d.files.Open(ctx, fsys.ExpandHome(home, name))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(io.NewSectionReader(fsys.ReaderAt(ctx, f), 0, maxKeyFile))
}

// takeKey imports a key and asks for its passphrase where it has one. It overwrites the passphrase after use, and the
// text of the key at the end.
func (d *Door) takeKey(name string, hosts []string, text, passphrase []byte) tea.Cmd {
	var key store.Key
	return d.work(func() (err error) {
		defer clear(passphrase)
		key, err = d.addKey(name, hosts, text, passphrase)
		return err
	}, func(err error) tea.Cmd {
		if !errors.Is(err, sshkeys.ErrPassphrase) {
			clear(text)
			return d.keyAdded(key, err)
		}
		var problem kit.TextID
		if len(passphrase) > 0 {
			problem = textWrong
		}
		return d.shell.TakeSecret(d.secret("vault/keysecret", problem, textAskKey), func(secret []byte, ok bool) tea.Cmd {
			if !ok {
				clear(text)
				return nil
			}
			return d.takeKey(name, hosts, text, secret)
		})
	})
}

func (p *page) showPublic() tea.Cmd {
	key, _ := p.markedKey()
	return p.door.showPublic(key)
}

// showPublic shows the public half and hands it to the clipboard.
func (d *Door) showPublic(key store.Key) tea.Cmd {
	d.shell.Confirm(tui.Prompt{Screen: "vault/public", Title: textPublic, Question: d.lookup(textPublicCopied), Notice: true, Details: []string{key.Public, d.lookup(textPublicUse)}}, nil)
	return d.shell.Copy(key.Public)
}

func (p *page) askHosts() tea.Cmd {
	key, _ := p.markedKey()
	d := p.door
	return d.shell.AskForm(tui.FormPrompt{Screen: "vault/hosts", Edits: true, Title: textHosts, Yes: textSetHosts, Check: d.check, Fields: []kit.FormField{d.hostsField(key.Hosts)},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			hosts, _ := sshkeys.ParseHosts(values[fieldHosts].Text)
			return d.work(func() error { return d.keys.Assign(key.ID, hosts) }, func(err error) tea.Cmd {
				d.result(err, textHostsSet, nil)
				if d.page == nil {
					return nil
				}
				return d.page.load()
			})
		}})
}

// placeOf is what the list says about where an entry belongs.
func (p *page) placeOf(e vault.Entry) string {
	if e.Kind == vault.GitToken {
		return p.accounts[e.ID].Address
	}
	key, ok := p.keys[e.ID]
	switch {
	case !ok:
		return ""
	case len(key.Hosts) == 0:
		return p.door.lookup(textEveryHost)
	}
	return strings.Join(key.Hosts, ", ")
}
