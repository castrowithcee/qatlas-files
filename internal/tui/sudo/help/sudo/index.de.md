---
title: sudo
keywords: [sudo, root, Passwort, Rechte, Berechtigung]
---
# Wann qfiles fragt

qfiles arbeitet mit deinen eigenen Rechten. Reichen sie nicht, bietet es an, mit sudo weiterzumachen, auf diesem Gerät wie auf jedem anderen Host. Was du nicht selbst angefordert hast, etwa eine Vorschau, löst die Frage nie aus.

- Gib dein Passwort für diesen Host ein. Will sudo keines, fragt qfiles trotzdem, ob es sudo nutzen soll.
- Ein Nein ändert nichts. Die Operation scheitert dann an den fehlenden Rechten.

# Wie lange es gilt

- Die Einstellungen legen fest, wie lange sudo auf einem Host offen bleibt: für jede Operation, für einige Minuten oder bis qfiles endet. Eine Änderung zählt ab der nächsten Frage.
- Die Kopfzeile zeigt die Zeit, die bleibt. {sudo.end} beendet sudo auf dem Host des Tabs, {sudo.end.all} auf allen Hosts.
- Löschen und Überschreiben fragen weiterhin vorher.

# Was die Rechte bekommt

Nur der Dateidienst von OpenSSH läuft als root, nie qfiles, eine Shell, git oder eine Suche. Das Passwort geht einmal an sudo und wird nicht gespeichert. Auf manchen Hosts fehlt der Dienst: Debian und Ubuntu bringen ihn mit dem Paket openssh-sftp-server mit, RHEL mit openssh-server.
