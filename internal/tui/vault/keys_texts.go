package vault

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textNewKey        kit.TextID = "vault.keys.new"
	textImport        kit.TextID = "vault.keys.import"
	textPublic        kit.TextID = "vault.keys.public"
	textHosts         kit.TextID = "vault.keys.hosts"
	textExplainNew    kit.TextID = "vault.explain.keys.new"
	textExplainImport kit.TextID = "vault.explain.keys.import"
	textExplainPublic kit.TextID = "vault.explain.keys.public"
	textExplainHosts  kit.TextID = "vault.explain.keys.hosts"
	textNoKeyMarked   kit.TextID = "vault.refuse.key"
	textCreateKey     kit.TextID = "vault.keys.create"
	textImportKey     kit.TextID = "vault.keys.take"
	textSetHosts      kit.TextID = "vault.keys.set"
	textHostsField    kit.TextID = "vault.keys.hosts.field"
	textHostsHint     kit.TextID = "vault.keys.hosts.hint"
	textBadHost       kit.TextID = "vault.keys.hosts.bad"
	textHostsSet      kit.TextID = "vault.keys.hosts.done"
	textEveryHost     kit.TextID = "vault.keys.hosts.every"
	textColumnHosts   kit.TextID = "vault.column.hosts"
	textNeedsName     kit.TextID = "vault.keys.needs.name"
	textNeedsFile     kit.TextID = "vault.keys.needs.file"
	textFileField     kit.TextID = "vault.keys.file"
	textFileHint      kit.TextID = "vault.keys.file.hint"
	textAskKey        kit.TextID = "vault.ask.key"
	textBadKey        kit.TextID = "vault.keys.bad"
	textKnownKey      kit.TextID = "vault.keys.known"
	textNoFile        kit.TextID = "vault.keys.nofile"
	textFileDenied    kit.TextID = "vault.keys.denied"
	textPublicCopied  kit.TextID = "vault.keys.public.copied"
	textPublicUse     kit.TextID = "vault.keys.public.use"
)

func keysEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textNewKey:        "new SSH key",
		textImport:        "import SSH key",
		textPublic:        "public key",
		textHosts:         "hosts of key",
		textExplainNew:    "Makes a new SSH key (Ed25519) in the vault. Without a vault, creates the vault first.",
		textExplainImport: "Takes an SSH key from a file into the vault. The file stays.",
		textExplainPublic: "Shows and copies the public half of the marked SSH key.",
		textExplainHosts:  "Sets the hosts the marked SSH key is for.",
		textNoKeyMarked:   "No SSH key is marked.",
		textCreateKey:     "create",
		textImportKey:     "import",
		textSetHosts:      "set",
		textHostsField:    "Hosts",
		textHostsHint:     "Names as in \"ssh <name>\". Without one, every host is offered the key while the vault is open.",
		textBadHost:       "%q is no host.",
		textHostsSet:      "The hosts of the key are set.",
		textEveryHost:     "every host",
		textColumnHosts:   "For",
		textNeedsName:     "A key needs a name.",
		textNeedsFile:     "Name the file of the private key.",
		textFileField:     "Private key",
		textFileHint:      "The file on this device stays as it is.",
		textAskKey:        "Passphrase of the key:",
		textBadKey:        "This is no private SSH key qfiles can use.",
		textKnownKey:      "The vault has this key already.",
		textNoFile:        "There is no such file.",
		textFileDenied:    "You have no permission to read this file.",
		textPublicCopied:  "The public key, also handed to the clipboard",
		textPublicUse:     "A host lets the key in once this line is in ~/.ssh/authorized_keys there.",
	}
}

func keysGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textNewKey:        "Neuer SSH-Schlüssel",
		textImport:        "SSH-Schlüssel übernehmen",
		textPublic:        "Öffentlicher Schlüssel",
		textHosts:         "Hosts des Schlüssels",
		textExplainNew:    "Erzeugt einen neuen SSH-Schlüssel (Ed25519) im Tresor. Ohne Tresor legt es zuerst den Tresor an.",
		textExplainImport: "Übernimmt einen SSH-Schlüssel aus einer Datei in den Tresor. Die Datei bleibt.",
		textExplainPublic: "Zeigt und kopiert den öffentlichen Teil des markierten SSH-Schlüssels.",
		textExplainHosts:  "Legt fest, für welche Hosts der markierte SSH-Schlüssel ist.",
		textNoKeyMarked:   "Kein SSH-Schlüssel ist markiert.",
		textCreateKey:     "Erzeugen",
		textImportKey:     "Übernehmen",
		textSetHosts:      "Festlegen",
		textHostsField:    "Hosts",
		textHostsHint:     "Namen wie in „ssh <name>“. Ohne einen wird der Schlüssel jedem Host angeboten, solange der Tresor offen ist.",
		textBadHost:       "%q ist kein Host.",
		textHostsSet:      "Die Hosts des Schlüssels sind festgelegt.",
		textEveryHost:     "jeder Host",
		textColumnHosts:   "Für",
		textNeedsName:     "Ein Schlüssel braucht einen Namen.",
		textNeedsFile:     "Nenne die Datei des privaten Schlüssels.",
		textFileField:     "Privater Schlüssel",
		textFileHint:      "Die Datei auf diesem Gerät bleibt, wie sie ist.",
		textAskKey:        "Passphrase des Schlüssels:",
		textBadKey:        "Das ist kein privater SSH-Schlüssel, den qfiles nutzen kann.",
		textKnownKey:      "Der Tresor hat diesen Schlüssel schon.",
		textNoFile:        "Diese Datei gibt es nicht.",
		textFileDenied:    "Dir fehlt das Recht, diese Datei zu lesen.",
		textPublicCopied:  "Der öffentliche Schlüssel, auch an die Zwischenablage übergeben",
		textPublicUse:     "Ein Host nimmt den Schlüssel an, sobald diese Zeile dort in ~/.ssh/authorized_keys steht.",
	}
}
