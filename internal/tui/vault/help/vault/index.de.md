---
title: Tresor
keywords: [Tresor, SSH-Schlüssel, Passphrase, Wiederherstellungsschlüssel, verschlüsselt, sperren]
---
# Wofür er da ist

Der Tresor bewahrt SSH-Schlüssel und ungespeicherte Änderungen an geschützten Dateien verschlüsselt auf diesem Gerät auf. Er ist freiwillig: Ohne ihn funktioniert qfiles und fragt nie danach. Er enthält nie Passwörter und wird nie auf einen Host kopiert.

# Öffnen und sperren

- {vault} öffnet die Seite des Tresors, {vault.create} legt ihn dort an.
- qfiles fragt erst nach der Passphrase, wenn etwas den Tresor braucht. {lock} öffnet oder sperrt ihn jederzeit.
- Der Tresor sperrt von selbst nach einigen Minuten ohne Nutzung, einstellbar in den Einstellungen, und wenn qfiles endet.
- Solange er gesperrt ist, warten neue Einträge verschlüsselt und kommen beim Öffnen dazu.

# SSH-Schlüssel

Ein Schlüssel im Tresor meldet dich an Hosts an, ohne je eine Datei auf diesem Gerät zu sein. Die Schlüssel in ~/.ssh und in deinem ssh-agent funktionieren daneben weiter.

- {new} erzeugt einen neuen Schlüssel, {vault.import} übernimmt einen aus einer Datei. qfiles löscht diese Datei nicht.
- {vault.public} zeigt und kopiert den öffentlichen Teil. Trage diese Zeile auf dem Host in ~/.ssh/authorized_keys ein.
- {vault.hosts} legt fest, für welche Hosts ein Schlüssel ist. qfiles fragt dann nach der Passphrase des Tresors, sobald so ein Host den Schlüssel annimmt. Ein Schlüssel ohne Hosts wird jedem Host angeboten, aber nur solange der Tresor offen ist.
- Ein Host, an den du deinen Agent weiterleitest, sieht nie die Schlüssel des Tresors, nur deinen eigenen Agent.

# Passphrase und Wiederherstellungsschlüssel

Jedes von beiden öffnet den Tresor, sonst nichts, auch nicht sudo. Verlierst du beide, ist der Inhalt verloren.

- qfiles zeigt den Wiederherstellungsschlüssel einmal. Bewahre ihn nicht auf diesem Gerät auf.
- {vault.passphrase} setzt eine neue Passphrase mit der alten oder mit dem Wiederherstellungsschlüssel.
- {vault.recovery} ersetzt den Wiederherstellungsschlüssel, solange der Tresor offen ist.
