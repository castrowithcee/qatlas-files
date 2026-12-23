---
title: sudo
keywords: [sudo, root, Passwort, Rechte, Berechtigung]
---
# Wann qfiles fragt

qfiles arbeitet mit deinen eigenen Rechten. Reichen sie nicht, bietet es an, mit sudo weiterzumachen, auf diesem Gerät wie auf jedem anderen Host. Unter Windows treten Administratorrechte an seine Stelle, die eine eigene Seite haben. Was du nicht selbst angefordert hast, etwa eine Vorschau, löst die Frage nie aus.

- Die Frage nennt den Host und den Pfad, der verweigert wurde, und sagt, wie lange sudo dort offen bliebe: für diese eine Operation, für einige Minuten oder bis qfiles endet.
- Will sudo ein Passwort, tippst du es verdeckt und {enter} sendet es. Nach einem falschen kommt die Frage erneut. Will sudo keines, fragt qfiles trotzdem, ob es sudo nutzen soll, und {confirm} sagt ja.
- {back} ist ein Nein. Nichts ändert sich, und die Operation scheitert an den fehlenden Rechten.

# Wie lange es gilt

- Die Einstellungen legen fest, wie lange sudo auf einem Host offen bleibt: für jede Operation, für einige Minuten oder bis qfiles endet. Eine Änderung zählt ab der nächsten Frage.
- Solange sudo offen ist, liest und ändert qfiles die Dateien dieses Hosts mit den Rechten von root, auch in einem Ordner, der dir verschlossen war. Die Kopfzeile zeigt `sudo` mit der Zeit, die bleibt. {sudo.end} beendet sudo auf dem Host des Tabs, {sudo.end.all} auf allen Hosts.
- Löschen und Überschreiben fragen weiterhin vorher.

# Was die Rechte bekommt

Nur der Dateidienst von OpenSSH läuft als root, nie qfiles, eine Shell, git oder eine Suche. Das Passwort geht einmal an sudo und wird nicht gespeichert. Auf manchen Hosts fehlt der Dienst: Debian und Ubuntu bringen ihn mit dem Paket openssh-sftp-server mit, RHEL mit openssh-server.
