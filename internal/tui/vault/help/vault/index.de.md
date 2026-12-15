---
title: Tresor
keywords: [Tresor, Passphrase, Wiederherstellungsschlüssel, verschlüsselt, sperren]
---
# Wofür er da ist

Der Tresor bewahrt SSH-Schlüssel und ungespeicherte Änderungen an geschützten Dateien verschlüsselt auf diesem Gerät auf. Er ist freiwillig: Ohne ihn funktioniert qfiles und fragt nie danach. Er enthält nie Passwörter und wird nie auf einen Host kopiert.

# Öffnen und sperren

- {vault} öffnet die Seite des Tresors, {vault.create} legt ihn dort an.
- qfiles fragt erst nach der Passphrase, wenn etwas den Tresor braucht. {lock} öffnet oder sperrt ihn jederzeit.
- Der Tresor sperrt von selbst nach einigen Minuten ohne Nutzung, einstellbar in den Einstellungen, und wenn qfiles endet.
- Solange er gesperrt ist, warten neue Einträge verschlüsselt und kommen beim Öffnen dazu.

# Passphrase und Wiederherstellungsschlüssel

Jedes von beiden öffnet den Tresor, sonst nichts, auch nicht sudo. Verlierst du beide, ist der Inhalt verloren.

- qfiles zeigt den Wiederherstellungsschlüssel einmal. Bewahre ihn nicht auf diesem Gerät auf.
- {vault.passphrase} setzt eine neue Passphrase mit der alten oder mit dem Wiederherstellungsschlüssel.
- {vault.recovery} ersetzt den Wiederherstellungsschlüssel, solange der Tresor offen ist.
