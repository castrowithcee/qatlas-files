package vault

import (
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/accounts"
)

const (
	textNeed     kit.TextID = "vault.need"
	textAccounts kit.TextID = "account.title"

	textAccountNew           kit.TextID = "account.new"
	textAccountToken         kit.TextID = "account.token"
	textAccountCheck         kit.TextID = "account.check"
	textAccountRemove        kit.TextID = "account.remove"
	textExplainAccountNew    kit.TextID = "account.explain.new"
	textExplainAccountToken  kit.TextID = "account.explain.token"
	textExplainAccountCheck  kit.TextID = "account.explain.check"
	textExplainAccountRemove kit.TextID = "account.explain.remove"

	textServiceField kit.TextID = "account.field.service"
	textAddressField kit.TextID = "account.field.address"
	textAddressHint  kit.TextID = "account.hint.address"
	textAccountHint  kit.TextID = "account.hint.name"
	textAccountNext  kit.TextID = "account.next"
	textAccountKnown kit.TextID = "account.known"
	textNoAccounts   kit.TextID = "account.none"

	textNeedsGitHub kit.TextID = "account.needs.github"
	textNeedsGitLab kit.TextID = "account.needs.gitlab"
	textNeedsGitea  kit.TextID = "account.needs.gitea"

	textAskToken   kit.TextID = "account.ask.token"
	textAsking     kit.TextID = "account.asking"
	textAskingStop kit.TextID = "account.asking.stop"
	textStop       kit.TextID = "account.stop"
	textStopped    kit.TextID = "account.stopped"
	textWide       kit.TextID = "account.wide"
	textWideThen   kit.TextID = "account.wide.then"
	textWideYes    kit.TextID = "account.wide.yes"
	textForget     kit.TextID = "account.forget"
	textForgetThen kit.TextID = "account.forget.then"

	textAccountAdded   kit.TextID = "account.added"
	textTokenRenewed   kit.TextID = "account.renewed"
	textAccountRemoved kit.TextID = "account.removed"
	textWorks          kit.TextID = "account.works"
	textWorksWide      kit.TextID = "account.works.wide"

	textBadToken       kit.TextID = "account.bad.token"
	textFewRights      kit.TextID = "account.bad.rights"
	textBadAddress     kit.TextID = "account.bad.address"
	textNoAddress      kit.TextID = "account.bad.form"
	textPlainAddress   kit.TextID = "account.bad.http"
	textBadCertificate kit.TextID = "account.bad.certificate"
	textBusy           kit.TextID = "account.bad.busy"
	textBusyFor        kit.TextID = "account.bad.busyfor"
	textAway           kit.TextID = "account.bad.away"
	textTokenGone      kit.TextID = "account.bad.gone"
	textMoreRepos      kit.TextID = "account.bad.more"
)

// needs names the least rights of a token for each kind of Git host.
var needs = map[accounts.Service]kit.TextID{accounts.GitHub: textNeedsGitHub, accounts.GitLab: textNeedsGitLab,
	accounts.Gitea: textNeedsGitea, accounts.Forgejo: textNeedsGitea, accounts.Codeberg: textNeedsGitea}

func accountsEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textNeed: "This needs the vault, and there is none. Create it now?", textAccounts: "Git accounts",

		textAccountNew: "add Git account", textAccountToken: "renew Git token", textAccountCheck: "check Git account", textAccountRemove: "remove Git account",
		textExplainAccountNew:    "Adds an account at GitHub, GitLab, Codeberg, Forgejo or Gitea, with its token in the vault.",
		textExplainAccountToken:  "Puts another token in place of the one of an account.",
		textExplainAccountCheck:  "Asks the Git host whether the token of an account still works.",
		textExplainAccountRemove: "Removes an account and its token from this device.",

		textServiceField: "Git host", textAddressField: "Address", textAddressHint: "Such as git.example.org or git.example.org/gitea.",
		textAccountHint: "Any name. Empty is the name of the host.", textAccountNext: "go on",
		textAccountKnown: "There is an account called %s already.", textNoAccounts: "There is no Git account.",

		textNeedsGitHub: "Least rights: a fine-grained token with Metadata: read for your repositories.",
		textNeedsGitLab: "Least rights: a token with the scope read_api.",
		textNeedsGitea:  "Least rights: a token with read:user and read:repository.",

		textAskToken: "Token for %s:", textAsking: "Asking %s …", textAskingStop: "The Git host says who the token belongs to.", textStop: "stop", textStopped: "Stopped. Nothing is kept.",
		textWide: "The token may do more than read. Keep it all the same?", textWideThen: "qfiles only reads, but whoever gets the token can do more.", textWideYes: "keep",
		textForget: "Remove the account %s?", textForgetThen: "Its token leaves the vault. At the Git host it stays valid until you revoke it there.",

		textAccountAdded: "The account is added.", textTokenRenewed: "The new token counts now.", textAccountRemoved: "The account is removed.",
		textWorks: "%s: the token works, for the user %s.", textWorksWide: "%s: the token works, for the user %s. It may do more than read: %s",

		textBadToken: "The Git host does not accept this token. It is wrong, has expired or was revoked.", textFewRights: "The token may not read enough.",
		textBadAddress: "There is no such Git host at this address.", textNoAddress: "This is no address of a Git host.",
		textPlainAddress:   "http is only for this device. Use https.",
		textBadCertificate: "This device does not trust the certificate of the Git host. Add its authority to the certificates of the system.",
		textBusy:           "The Git host takes no more requests for now. Try again later.", textAway: "The Git host cannot be reached.",
		textBusyFor: "The Git host takes no more requests for now. Try again in %d min.", textTokenGone: "The vault holds no token for this account. Renew it.", textMoreRepos: "There are too many repositories. The list lacks the oldest.",
	}
}

func accountsGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textNeed: "Das braucht den Tresor, und es gibt keinen. Jetzt anlegen?", textAccounts: "Git-Konten",

		textAccountNew: "Git-Konto anlegen", textAccountToken: "Git-Token erneuern", textAccountCheck: "Git-Konto prüfen", textAccountRemove: "Git-Konto entfernen",
		textExplainAccountNew:    "Legt ein Konto bei GitHub, GitLab, Codeberg, Forgejo oder Gitea an, mit dem Token im Tresor.",
		textExplainAccountToken:  "Ersetzt das Token eines Kontos durch ein anderes.",
		textExplainAccountCheck:  "Fragt den Git-Host, ob das Token eines Kontos noch funktioniert.",
		textExplainAccountRemove: "Entfernt ein Konto und sein Token von diesem Gerät.",

		textServiceField: "Git-Host", textAddressField: "Adresse", textAddressHint: "Zum Beispiel git.example.org oder git.example.org/gitea.",
		textAccountHint: "Ein beliebiger Name. Leer gilt der Name des Hosts.", textAccountNext: "Weiter",
		textAccountKnown: "Es gibt schon ein Konto namens %s.", textNoAccounts: "Es gibt kein Git-Konto.",

		textNeedsGitHub: "Kleinste Rechte: ein fine-grained Token mit Metadata: read für deine Repos.",
		textNeedsGitLab: "Kleinste Rechte: ein Token mit dem Scope read_api.",
		textNeedsGitea:  "Kleinste Rechte: ein Token mit read:user und read:repository.",

		textAskToken: "Token für %s:", textAsking: "Frage %s …", textAskingStop: "Der Git-Host sagt, wem das Token gehört.", textStop: "Abbrechen", textStopped: "Abgebrochen. Nichts ist gespeichert.",
		textWide: "Das Token darf mehr als lesen. Trotzdem speichern?", textWideThen: "qfiles liest nur, aber wer das Token bekommt, kann mehr.", textWideYes: "Speichern",
		textForget: "Das Konto %s entfernen?", textForgetThen: "Sein Token verlässt den Tresor. Beim Git-Host bleibt es gültig, bis du es dort widerrufst.",

		textAccountAdded: "Das Konto ist angelegt.", textTokenRenewed: "Das neue Token gilt jetzt.", textAccountRemoved: "Das Konto ist entfernt.",
		textWorks: "%s: Das Token funktioniert, für den Benutzer %s.", textWorksWide: "%s: Das Token funktioniert, für den Benutzer %s. Es darf mehr als lesen: %s",

		textBadToken: "Der Git-Host nimmt dieses Token nicht an. Es ist falsch, abgelaufen oder widerrufen.", textFewRights: "Das Token darf nicht genug lesen.",
		textBadAddress: "Unter dieser Adresse gibt es keinen solchen Git-Host.", textNoAddress: "Das ist keine Adresse eines Git-Hosts.",
		textPlainAddress:   "http gilt nur für dieses Gerät. Nimm https.",
		textBadCertificate: "Dieses Gerät vertraut dem Zertifikat des Git-Hosts nicht. Nimm seine Zertifizierungsstelle in die Zertifikate des Systems auf.",
		textBusy:           "Der Git-Host nimmt gerade keine Anfragen mehr an. Versuche es später erneut.", textAway: "Der Git-Host ist nicht erreichbar.",
		textBusyFor: "Der Git-Host nimmt gerade keine Anfragen mehr an. Versuche es in %d Min. erneut.", textTokenGone: "Der Tresor hat kein Token für dieses Konto. Erneuere es.", textMoreRepos: "Es sind zu viele Repositorys. In der Liste fehlen die ältesten.",
	}
}
