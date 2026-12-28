package vault

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

const (
	textName kit.TextID = "vault.name"

	textLock              kit.TextID = "vault.lock"
	textCreate            kit.TextID = "vault.create"
	textPassphrase        kit.TextID = "vault.passphrase"
	textRecovery          kit.TextID = "vault.recovery"
	textExplainOpen       kit.TextID = "vault.explain.open"
	textExplainLock       kit.TextID = "vault.explain.lock"
	textExplainCreate     kit.TextID = "vault.explain.create"
	textExplainPassphrase kit.TextID = "vault.explain.passphrase"
	textExplainRecovery   kit.TextID = "vault.explain.recovery"
	textExplainDelete     kit.TextID = "vault.explain.delete"

	textNoVault  kit.TextID = "vault.refuse.none"
	textHasVault kit.TextID = "vault.refuse.exists"
	textIsLocked kit.TextID = "vault.refuse.locked"
	textNoEntry  kit.TextID = "vault.refuse.entry"

	textAskSecret kit.TextID = "vault.ask.secret"
	textAskNew    kit.TextID = "vault.ask.new"
	textAskAgain  kit.TextID = "vault.ask.again"
	textAskOld    kit.TextID = "vault.ask.old"
	textWrong     kit.TextID = "vault.wrong"
	textEmpty     kit.TextID = "vault.empty"
	textDiffers   kit.TextID = "vault.differs"

	textWorking       kit.TextID = "vault.working"
	textFailed        kit.TextID = "vault.failed"
	textOpened        kit.TextID = "vault.opened"
	textLocked        kit.TextID = "vault.locked"
	textCreated       kit.TextID = "vault.created"
	textPassphraseSet kit.TextID = "vault.passphrase.set"
	textRenewed       kit.TextID = "vault.renewed"
	textDeleted       kit.TextID = "vault.deleted"

	textRecoveryKey kit.TextID = "vault.key"
	textKeyOnce     kit.TextID = "vault.key.once"
	textKeyUse      kit.TextID = "vault.key.use"
	textRenew       kit.TextID = "vault.renew"
	textRenewThen   kit.TextID = "vault.renew.then"
	textDelete      kit.TextID = "vault.delete"
	textDeleteThen  kit.TextID = "vault.delete.then"

	textAbout         kit.TextID = "vault.about"
	textAboutOpen     kit.TextID = "vault.about.open"
	textAboutCreate   kit.TextID = "vault.about.create"
	textPageLocked    kit.TextID = "vault.page.locked"
	textForgotten     kit.TextID = "vault.page.forgotten"
	textWaiting       kit.TextID = "vault.page.waiting"
	textNoRecoveryKey kit.TextID = "vault.page.norecovery"
	textBrokenThen    kit.TextID = "vault.page.broken"
	textNoEntries     kit.TextID = "vault.page.empty"
	textColumnName    kit.TextID = "vault.column.name"
	textColumnChanged kit.TextID = "vault.column.changed"
	textKindKeys      kit.TextID = "vault.kind.keys"
	textKindChanges   kit.TextID = "vault.kind.changes"
	textKindTokens    kit.TextID = "vault.kind.tokens"
)

var kindNames = map[vault.Kind]kit.TextID{vault.SSHKey: textKindKeys, vault.UnsavedChange: textKindChanges, vault.GitToken: textKindTokens}

func texts() i18n.Catalogs[kit.TextID] {
	out := i18n.Catalogs[kit.TextID]{i18n.English: english(), i18n.German: german()}
	maps.Copy(out[i18n.English], keysEnglish())
	maps.Copy(out[i18n.German], keysGerman())
	maps.Copy(out[i18n.English], accountsEnglish())
	maps.Copy(out[i18n.German], accountsGerman())
	return out
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName: "Vault",

		textLock: "lock or unlock vault", textCreate: "create vault", textPassphrase: "change passphrase", textRecovery: "new recovery key",
		textExplainOpen: "Opens the page of the vault.", textExplainLock: "Locks the vault, or opens it with the passphrase.",
		textExplainCreate:     "Creates the vault with a passphrase and a recovery key.",
		textExplainPassphrase: "Sets a new passphrase with the old one or the recovery key.",
		textExplainRecovery:   "Replaces the recovery key and shows the new one once.",
		textExplainDelete:     "Deletes the marked entry from the vault after a question.",

		textNoVault: "There is no vault. The area Vault creates one.", textHasVault: "There is a vault already.",
		textIsLocked: "The vault is locked. {lock} opens it.", textNoEntry: "No entry is marked.",

		textAskSecret: "Passphrase or recovery key:", textAskNew: "New passphrase:", textAskAgain: "The new passphrase once more:",
		textAskOld: "Passphrase until now, or recovery key:",
		textWrong:  "That does not fit.", textEmpty: "It must not be empty.", textDiffers: "The two were not the same.",

		textWorking: "One moment …", textFailed: "The vault reports: %s",
		textOpened: "The vault is open.", textLocked: "The vault is locked.", textCreated: "The vault is created and open.",
		textPassphraseSet: "The new passphrase counts now.", textRenewed: "The new recovery key counts now.", textDeleted: "The entry is deleted.",

		textRecoveryKey: "Recovery key", textKeyOnce: "Write down the recovery key now. qfiles never shows it again.",
		textKeyUse: "It opens the vault like the passphrase. Keep it away from this device.",
		textRenew:  "Make a new recovery key?", textRenewThen: "The one until now stops working.",
		textDelete: "Delete %s from the vault?", textDeleteThen: "It cannot be restored.",

		textAbout:       "There is no vault, and qfiles works without one. It keeps SSH keys, tokens for Git hosts and unsaved changes to protected files encrypted on this device.",
		textAboutOpen:   "Only your passphrase and a recovery key open it, not sudo.",
		textAboutCreate: "{new} creates the vault.",
		textPageLocked:  "The vault is locked. {lock} opens it.", textForgotten: "Forgot the passphrase? {vault.passphrase} sets a new one with the recovery key.",
		textWaiting:       "Entries that wait until the vault opens: %d",
		textNoRecoveryKey: "This vault has no recovery key. {vault.recovery} makes one.",
		textBrokenThen:    "qfiles leaves the files of the vault alone.",
		textNoEntries:     "The vault is empty.", textColumnName: "Name", textColumnChanged: "Changed",
		textKindKeys: "SSH keys", textKindChanges: "Unsaved changes", textKindTokens: "Tokens for Git hosts",

		textAboutOpen + tui.WindowsEnding: "Only your passphrase and a recovery key open it, not administrator rights.",
	}
}

func german() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName: "Tresor",

		textLock: "Tresor sperren oder öffnen", textCreate: "Tresor anlegen", textPassphrase: "Passphrase ändern", textRecovery: "Neuer Wiederherstellungsschlüssel",
		textExplainOpen: "Öffnet die Seite des Tresors.", textExplainLock: "Sperrt den Tresor oder öffnet ihn mit der Passphrase.",
		textExplainCreate:     "Legt den Tresor mit Passphrase und Wiederherstellungsschlüssel an.",
		textExplainPassphrase: "Setzt eine neue Passphrase mit der alten oder dem Wiederherstellungsschlüssel.",
		textExplainRecovery:   "Ersetzt den Wiederherstellungsschlüssel und zeigt den neuen einmal.",
		textExplainDelete:     "Löscht den markierten Eintrag nach einer Rückfrage aus dem Tresor.",

		textNoVault: "Es gibt keinen Tresor. Im Bereich Tresor legst du ihn an.", textHasVault: "Es gibt schon einen Tresor.",
		textIsLocked: "Der Tresor ist gesperrt. {lock} öffnet ihn.", textNoEntry: "Kein Eintrag ist markiert.",

		textAskSecret: "Passphrase oder Wiederherstellungsschlüssel:", textAskNew: "Neue Passphrase:", textAskAgain: "Die neue Passphrase noch einmal:",
		textAskOld: "Bisherige Passphrase oder Wiederherstellungsschlüssel:",
		textWrong:  "Das passt nicht.", textEmpty: "Sie darf nicht leer sein.", textDiffers: "Die beiden waren nicht gleich.",

		textWorking: "Einen Moment …", textFailed: "Der Tresor meldet: %s",
		textOpened: "Der Tresor ist offen.", textLocked: "Der Tresor ist gesperrt.", textCreated: "Der Tresor ist angelegt und offen.",
		textPassphraseSet: "Die neue Passphrase gilt jetzt.", textRenewed: "Der neue Wiederherstellungsschlüssel gilt jetzt.", textDeleted: "Der Eintrag ist gelöscht.",

		textRecoveryKey: "Wiederherstellungsschlüssel", textKeyOnce: "Notiere den Wiederherstellungsschlüssel jetzt. qfiles zeigt ihn nie wieder.",
		textKeyUse: "Er öffnet den Tresor wie die Passphrase. Bewahre ihn nicht auf diesem Gerät auf.",
		textRenew:  "Einen neuen Wiederherstellungsschlüssel erzeugen?", textRenewThen: "Der bisherige gilt dann nicht mehr.",
		textDelete: "%s aus dem Tresor löschen?", textDeleteThen: "Das lässt sich nicht rückgängig machen.",

		textAbout:       "Es gibt keinen Tresor, und qfiles funktioniert auch ohne. Er bewahrt SSH-Schlüssel, Tokens für Git-Hosts und ungespeicherte Änderungen an geschützten Dateien verschlüsselt auf diesem Gerät auf.",
		textAboutOpen:   "Nur deine Passphrase und ein Wiederherstellungsschlüssel öffnen ihn, sudo nicht.",
		textAboutCreate: "{new} legt den Tresor an.",
		textPageLocked:  "Der Tresor ist gesperrt. {lock} öffnet ihn.", textForgotten: "Passphrase vergessen? {vault.passphrase} setzt mit dem Wiederherstellungsschlüssel eine neue.",
		textWaiting:       "Einträge, die auf das Öffnen des Tresors warten: %d",
		textNoRecoveryKey: "Dieser Tresor hat keinen Wiederherstellungsschlüssel. {vault.recovery} erzeugt einen.",
		textBrokenThen:    "qfiles lässt die Dateien des Tresors unverändert.",
		textNoEntries:     "Der Tresor ist leer.", textColumnName: "Name", textColumnChanged: "Geändert",
		textKindKeys: "SSH-Schlüssel", textKindChanges: "Ungespeicherte Änderungen", textKindTokens: "Tokens für Git-Hosts",

		textAboutOpen + tui.WindowsEnding: "Nur deine Passphrase und ein Wiederherstellungsschlüssel öffnen ihn, Administratorrechte nicht.",
	}
}
