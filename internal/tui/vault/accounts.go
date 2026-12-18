package vault

import (
	"context"
	"errors"
	"math"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/accounts"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// The actions for accounts at Git hosts. They have no keys and stand in the command search.
const (
	ActAccountNew    kit.ActionID = "account.new"
	ActAccountToken  kit.ActionID = "account.token"
	ActAccountCheck  kit.ActionID = "account.check"
	ActAccountRemove kit.ActionID = "account.remove"

	fieldService kit.FieldID = "service"
	fieldAddress kit.FieldID = "address"
	fieldAccount kit.FieldID = "account"
)

func (d *Door) accountActions() []tui.Action {
	command := func(id kit.ActionID, command string, help, explain kit.TextID, run func() tea.Cmd) tui.Action {
		return tui.Action{Action: kit.Action{ID: id, Level: kit.LevelLetter, Help: help, Explain: explain}, Command: command, Does: kit.CommandDo,
			Run: func(tui.Tab) tea.Cmd { return run() }}
	}
	return []tui.Action{
		command(ActAccountNew, "add git account", textAccountNew, textExplainAccountNew, d.newAccount),
		command(ActAccountToken, "renew git token", textAccountToken, textExplainAccountToken, func() tea.Cmd { return d.pickAccount(d.renewToken) }),
		command(ActAccountCheck, "check git account", textAccountCheck, textExplainAccountCheck, func() tea.Cmd { return d.pickAccount(d.checkAccount) }),
		command(ActAccountRemove, "remove git account", textAccountRemove, textExplainAccountRemove, func() tea.Cmd { return d.pickAccount(d.removeAccount) }),
	}
}

// accountForm is the form for a new account.
type accountForm struct {
	door  *Door
	known []store.Account
	// service is the choice the address was filled in for.
	service accounts.Service
}

// newAccount opens the vault first, so that no typed token is lost over it.
func (d *Door) newAccount() tea.Cmd {
	return d.Opened(func() tea.Cmd {
		return d.withAccounts(func(known []store.Account) tea.Cmd {
			first := accounts.Services[0]
			f := &accountForm{door: d, known: known, service: first}
			return f.ask(map[kit.FieldID]kit.FormValue{fieldService: {Choice: kit.ChoiceID(first)}, fieldAddress: {Text: first.Address()}})
		})
	})
}

func (d *Door) withAccounts(then func([]store.Account) tea.Cmd) tea.Cmd {
	var known []store.Account
	var err error
	return d.shell.Background(func() { known, err = d.accounts.List() }, func() tea.Cmd {
		if err != nil {
			d.shell.Notify(kit.MessageError, err.Error())
			return nil
		}
		return then(known)
	})
}

func (f *accountForm) ask(values map[kit.FieldID]kit.FormValue) tea.Cmd {
	var services []kit.Choice
	for _, s := range accounts.Services {
		services = append(services, kit.Choice{ID: kit.ChoiceID(s), Text: s.Title()})
	}
	return f.door.shell.AskForm(tui.FormPrompt{Screen: "vault/account", Title: textAccountNew, Yes: textAccountNext, Check: f.check, Note: f.note, Change: f.change,
		Fields: []kit.FormField{
			{ID: fieldService, Kind: kit.FieldChoice, Label: textServiceField, Choices: services, Value: values[fieldService]},
			{ID: fieldAddress, Kind: kit.FieldText, Label: textAddressField, Hint: textAddressHint, Value: values[fieldAddress]},
			{ID: fieldAccount, Kind: kit.FieldText, Label: textColumnName, Hint: textAccountHint, Value: values[fieldAccount]},
		},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			account := accountOf(values)
			return f.door.askToken(account, "", func(token []byte) error {
				_, err := f.door.accounts.Add(account, token)
				return err
			}, func() tea.Cmd { return f.ask(values) }, textAccountAdded)
		}})
}

// accountOf reads the form. An account without a name is called like its host.
func accountOf(values map[kit.FieldID]kit.FormValue) store.Account {
	address, _ := accounts.ParseAddress(values[fieldAddress].Text)
	name := strings.TrimSpace(values[fieldAccount].Text)
	if name == "" {
		name = accounts.HostOf(address)
	}
	return store.Account{Service: string(values[fieldService].Choice), Address: address, Name: name}
}

// change fills in the address of the chosen kind of Git host.
func (f *accountForm) change(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	chosen := accounts.Service(values[fieldService].Choice)
	if chosen == f.service {
		return nil
	}
	before := f.service.Address()
	f.service = chosen
	if typed := values[fieldAddress].Text; typed != before && chosen.Address() == "" {
		return nil
	}
	return map[kit.FieldID]string{fieldAddress: chosen.Address()}
}

func (f *accountForm) note(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	return map[kit.FieldID]string{fieldService: f.door.lookup(needs[accounts.Service(values[fieldService].Choice)])}
}

func (f *accountForm) check(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	wrong := map[kit.FieldID]string{}
	if _, err := accounts.ParseAddress(values[fieldAddress].Text); err != nil {
		wrong[fieldAddress] = f.door.lookup(problemOf(err))
	} else if account := accountOf(values); accounts.Named(f.known, account.Name) {
		wrong[fieldAccount] = f.door.lookup(textAccountKnown, account.Name)
	}
	return wrong
}

// askToken asks for a token of account, tries it and hands it to keep. Where the Git host itself is the problem, back
// leads to where that can be changed.
func (d *Door) askToken(account store.Account, problem kit.TextID, keep func(token []byte) error, back func() tea.Cmd, done kit.TextID) tea.Cmd {
	question := d.lookup(textAskToken, accounts.HostOf(account.Address))
	if problem != "" {
		question = d.lookup(problem) + " " + question
	}
	return d.shell.TakeSecret(tui.Prompt{Screen: "vault/token", Title: textAccounts, Question: question, Secret: true,
		Details: []string{d.lookup(needs[accounts.Service(account.Service)])}}, func(typed []byte, ok bool) tea.Cmd {
		if !ok {
			return nil
		}
		token := accounts.Trim(typed)
		store := func() tea.Cmd {
			return d.work(func() error {
				defer clear(typed)
				return keep(token)
			}, func(err error) tea.Cmd {
				return d.result(err, done, func() tea.Cmd {
					if d.page == nil {
						return nil
					}
					return d.page.load() // the vault has told of the token before its account was known
				})
			})
		}
		return d.asking(account, func(ctx context.Context) (accounts.Found, error) { return d.accounts.Try(ctx, account, token) }, func(found accounts.Found, err error) tea.Cmd {
			switch {
			case err == nil && len(found.Extra) == 0:
				return store()
			case err == nil:
				return d.shell.Decide(tui.Prompt{Screen: "vault/wide", Title: textAccounts, Question: d.lookup(textWide), Consequence: d.lookup(textWideThen),
					Details: []string{strings.Join(found.Extra, ", ")}, Yes: textWideYes}, func(yes bool) tea.Cmd {
					if yes {
						return store()
					}
					clear(typed)
					return nil
				})
			}
			clear(typed)
			if errors.Is(err, accounts.ErrToken) || errors.Is(err, accounts.ErrRights) {
				return d.askToken(account, problemOf(err), keep, back, done)
			}
			d.sayProblem(account, err)
			if errors.Is(err, context.Canceled) || back == nil {
				return nil
			}
			return back()
		})
	})
}

// asking shows that a Git host is asked, with a way to stop that, and runs then with the answer.
func (d *Door) asking(account store.Account, ask func(context.Context) (accounts.Found, error), then func(accounts.Found, error) tea.Cmd) tea.Cmd {
	ctx, stop := context.WithCancel(context.Background())
	running := true
	d.shell.Decide(tui.Prompt{Screen: "vault/asking", Title: textAccounts, Question: d.lookup(textAsking, accounts.HostOf(account.Address)), Notice: true,
		Details: []string{d.lookup(textAskingStop)}, No: textStop, While: func() bool { return running }}, func(bool) tea.Cmd { stop(); return nil })
	var found accounts.Found
	var err error
	return d.shell.Background(func() { found, err = ask(ctx) }, func() tea.Cmd {
		running = false
		stop()
		return then(found, err)
	})
}

// sayProblem says why a Git host gave no good answer. Stopping it oneself is no problem.
func (d *Door) sayProblem(account store.Account, err error) {
	if errors.Is(err, context.Canceled) {
		d.shell.Notify(kit.MessageStatus, d.lookup(textStopped))
		return
	}
	d.shell.Notify(kit.MessageError, account.Name+": "+d.Problem(err))
}

// Accounts are the accounts at Git hosts.
func (d *Door) Accounts() ([]store.Account, error) { return d.accounts.List() }

// Repos hands over the repositories of account page by page, see accounts.Accounts.Repos.
func (d *Door) Repos(ctx context.Context, account store.Account, each func([]accounts.Repo)) error {
	return d.accounts.Repos(ctx, account, each)
}

// AddAccount asks for a new account.
func (d *Door) AddAccount() tea.Cmd { return d.newAccount() }

// Problem says in a sentence why a Git host gave no good answer.
func (d *Door) Problem(err error) string {
	if wait := accounts.Wait(err); wait > 0 {
		return d.lookup(textBusyFor, int(math.Ceil(wait.Minutes())))
	}
	if id := problemOf(err); id != "" {
		return d.lookup(id)
	}
	return err.Error()
}

// problemOf is the text for an error of the accounts, empty for another one.
func problemOf(err error) kit.TextID {
	for _, p := range []struct {
		err  error
		text kit.TextID
	}{
		{accounts.ErrToken, textBadToken}, {accounts.ErrRights, textFewRights}, {accounts.ErrAddress, textBadAddress}, {accounts.ErrNoAddress, textNoAddress},
		{accounts.ErrPlain, textPlainAddress}, {accounts.ErrCertificate, textBadCertificate}, {accounts.ErrBusy, textBusy}, {accounts.ErrAway, textAway}, {vault.ErrNotFound, textTokenGone}, {vault.ErrLocked, textIsLocked},
		{accounts.ErrMore, textMoreRepos},
	} {
		if errors.Is(err, p.err) {
			return p.text
		}
	}
	return ""
}

// pickAccount shows the accounts and runs then with the chosen one.
func (d *Door) pickAccount(then func(store.Account) tea.Cmd) tea.Cmd {
	return d.withAccounts(func(known []store.Account) tea.Cmd {
		byID, items := map[kit.ItemID]store.Account{}, []kit.ListItem{}
		for _, a := range known {
			byID[kit.ItemID(a.ID)] = a
			items = append(items, kit.ListItem{ID: kit.ItemID(a.ID), Cells: []string{a.Name, a.Address}})
		}
		return d.shell.Pick(tui.Pick{Screen: "vault/accounts", Title: textAccounts, Empty: textNoAccounts,
			Columns: []kit.Column{{Title: textColumnName}, {Title: textAddressField, Flex: true, Dimmed: true}}, Items: items,
			Open: func(id kit.ItemID) tea.Cmd { return then(byID[id]) }})
	})
}

func (d *Door) renewToken(account store.Account) tea.Cmd {
	return d.Opened(func() tea.Cmd {
		return d.askToken(account, "", func(token []byte) error { return d.accounts.Renew(account, token) }, nil, textTokenRenewed)
	})
}

func (d *Door) checkAccount(account store.Account) tea.Cmd {
	return d.Opened(func() tea.Cmd {
		return d.asking(account, func(ctx context.Context) (accounts.Found, error) { return d.accounts.Check(ctx, account) }, func(found accounts.Found, err error) tea.Cmd {
			switch {
			case err != nil:
				d.sayProblem(account, err)
			case len(found.Extra) > 0:
				d.shell.Notify(kit.MessageWarning, d.lookup(textWorksWide, account.Name, found.User, strings.Join(found.Extra, ", ")))
			default:
				d.shell.Notify(kit.MessageResult, d.lookup(textWorks, account.Name, found.User))
			}
			return nil
		})
	})
}

func (d *Door) removeAccount(account store.Account) tea.Cmd {
	return d.Opened(func() tea.Cmd {
		return d.shell.Confirm(tui.Prompt{Screen: "vault/forget", Title: textAccounts, Question: d.lookup(textForget, account.Name), Consequence: d.lookup(textForgetThen),
			Yes: kit.TextKeyDelete, Danger: true, While: d.Open}, func() tea.Cmd {
			return d.work(func() error { return d.accounts.Delete(account.ID) }, func(err error) tea.Cmd { return d.result(err, textAccountRemoved, nil) })
		})
	})
}
