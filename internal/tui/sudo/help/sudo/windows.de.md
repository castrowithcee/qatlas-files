---
title: Administratorrechte unter Windows
keywords: [Windows, Administrator, Administratorrechte, UAC, Benutzerkontensteuerung, Rechte, Berechtigung, Program Files, Programme, SSH]
---
# Wann qfiles fragt

Auf diesem Gerät mit Windows treten Administratorrechte an die Stelle von sudo. qfiles arbeitet zuerst mit deinen eigenen Rechten. Reichen sie nicht, etwa in `C:\Program Files`, bietet es an, mit Administratorrechten weiterzumachen. Was du nicht selbst angefordert hast, etwa eine Vorschau, löst die Frage nie aus.

- Die Frage nennt den Pfad, der verweigert wurde, und sagt, wie lange die Rechte offen blieben. {confirm} macht weiter, und {back} ist ein Nein: Nichts ändert sich, und die Operation scheitert an den fehlenden Rechten.
- Nach deinem Ja öffnet Windows ein eigenes Fenster und fragt noch einmal. Meist will es nur ein Ja und kein Passwort. Bis du dort antwortest, steht in der Kopfzeile `Antworte im Fenster von Windows`, und du kannst in qfiles weiterarbeiten.
- Siehst du das Fenster nicht, suche in der Taskleiste nach einem blinkenden Schild. Nach einer Weile schließt es sich von selbst, das zählt als Nein.

# Das Fenster von Windows

Windows sagt dir dort, welches Programm diese Rechte will. Sieh es dir an, bevor du zustimmst:

- Das Programm ist `qfiles.exe`. Der Herausgeber ist unbekannt, solange die Datei keine Signatur für Windows trägt.
- Die Details zeigen den Pfad des Programms. Er muss dorthin führen, wo du qfiles installiert hast.
- Stimme nur zu, wenn du gerade selbst etwas in qfiles angefordert hast. Kommt das Fenster ohne das, lehne ab: Es stammt dann nicht von qfiles, egal welcher Name dort steht.

# Wie lange es gilt

- Die Einstellungen legen fest, wie lange die Rechte offen bleiben: für jede Operation, für einige Minuten oder bis qfiles endet. Eine Änderung zählt ab der nächsten Frage.
- Solange sie offen sind, zeigt die Kopfzeile `Administratorrechte` mit der Zeit, die bleibt, und qfiles nutzt sie überall, wo deine eigenen nicht reichen. {sudo.end} beendet sie, {sudo.end.all} ebenso. Eine laufende Operation kommt noch zum Ende, eine neue fragt wieder.
- Löschen mit diesen Rechten nutzt nie den Papierkorb. qfiles sagt das und löscht erst endgültig, wenn du zustimmst.

# Was die Rechte bekommt

Ein zweiter Prozess von qfiles ohne Fenster, der nur Dateien für das qfiles liest und ändert, das ihn gestartet hat, und mit ihm endet. Kein Editor, kein Befehl und keine Suche bekommt diese Rechte.

Ein schädliches Programm, das schon unter deinem Konto läuft, kann qfiles steuern und so an diese Rechte kommen, sobald du zugestimmt hast. Davor kann qfiles sie nicht schützen. Bei sudo auf anderen Systemen ist es genauso.

# Wenn es nicht geht

- **Dein Konto ist kein Administrator:** qfiles nennt das als Grund und fragt nicht. Die Zustimmung mit dem Passwort eines anderen Kontos hilft nicht, weil qfiles nur die Rechte deines eigenen nimmt.
- **Eine SSH-Sitzung auf diesem Gerät:** Windows kann sein Fenster dort nicht zeigen, und qfiles sagt das. Hat die Sitzung schon alle Rechte, braucht sie kein Fenster.
- **qfiles wurde als Administrator gestartet:** Es fragt nie, und in der Kopfzeile steht `Du bist Administrator`. Alles darin hat dann diese Rechte. Starte es also nur so, wenn es sein muss.
