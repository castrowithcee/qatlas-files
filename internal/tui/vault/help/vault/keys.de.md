---
title: SSH-Schlüssel im Tresor
keywords: [SSH-Schlüssel, Import, neuer Schlüssel, öffentlicher Schlüssel, Hosts, authorized_keys, Agent]
---
# SSH-Schlüssel

Ein Schlüssel im Tresor meldet dich an Hosts an, ohne je eine Datei auf diesem Gerät zu sein. Die Schlüssel in ~/.ssh und in deinem ssh-agent funktionieren daneben weiter.

- Ein Host, an den du deinen Agent weiterleitest, sieht nie die Schlüssel des Tresors, nur deinen eigenen Agent.

# Die Formulare

- {new} fragt in einem Formular nach einem Namen und den Hosts des neuen Schlüssels, und {save} erzeugt einen Ed25519-Schlüssel im Tresor. Gibt es keinen Tresor, legt es zuerst den Tresor an.
- {vault.import} fragt nach der Datei eines privaten Schlüssels auf diesem Gerät, `~/.ssh/` steht schon da, und nach den Hosts. {save} übernimmt den Schlüssel in den Tresor, und die Datei bleibt. Ein Schlüssel mit Passphrase fragt verdeckt danach, nach einer falschen erneut. Eine Datei, die kein brauchbarer Schlüssel ist, ein Schlüssel, den der Tresor schon hat, eine fehlende Datei und eine Datei, die du nicht lesen darfst, ergeben je eine Meldung.
- Hosts sind Namen wie in `ssh <name>`, durch Leerzeichen getrennt. Ein Schlüssel ohne Hosts wird jedem Host angeboten, aber nur solange der Tresor offen ist. qfiles fragt dann nach der Passphrase des Tresors, sobald so ein Host den Schlüssel annimmt.
- {vault.hosts} öffnet dasselbe Feld für den markierten Schlüssel, und {save} setzt die Hosts.
- Auf einen neuen oder importierten Schlüssel folgt ein Hinweis mit seinem öffentlichen Teil, der auch in der Zwischenablage liegt. {info} zeigt ihn erneut. Trage diese Zeile auf dem Host in `~/.ssh/authorized_keys` ein, und {back} schließt den Hinweis.
