---
title: Administratorrechte unter Windows
keywords: [Windows, Administrator, Administratorrechte, Standardkonto, Passwort, UAC, Benutzerkontensteuerung, Rechte, Berechtigung, Program Files, Programme, SSH]
---
# Wann qfiles fragt

Auf diesem Gerät mit Windows treten Administratorrechte an die Stelle von sudo. qfiles arbeitet zuerst mit deinen eigenen Rechten. Reichen sie nicht, etwa in `C:\Program Files`, bietet es an, mit Administratorrechten weiterzumachen. Was du nicht selbst angefordert hast, etwa eine Vorschau, löst die Frage nie aus.

- Die Frage nennt den Pfad, der verweigert wurde, und sagt, wie lange die Rechte offen blieben. {confirm} macht weiter, und {back} ist ein Nein: Nichts ändert sich, und die Operation scheitert an den fehlenden Rechten.
- Nach deinem Ja öffnet Windows ein eigenes Fenster und fragt noch einmal. Bist du Administrator, will es meist nur ein Ja und kein Passwort. Sonst will es ein Administratorkonto, siehe unten. Bis du dort antwortest, steht in der Kopfzeile `Antworte im Fenster von Windows`, und du kannst in qfiles weiterarbeiten.
- Siehst du das Fenster nicht, suche in der Taskleiste nach einem blinkenden Schild. Nach einer Weile schließt es sich von selbst, das zählt als Nein.

# Das Fenster von Windows

Windows sagt dir dort, welches Programm diese Rechte will. Sieh es dir an, bevor du zustimmst:

- Das Programm ist `qfiles.exe`. Der Herausgeber ist unbekannt, solange die Datei keine Signatur für Windows trägt.
- Die Details zeigen den Pfad des Programms. Er muss dorthin führen, wo du qfiles installiert hast. Name und Pfad beweisen nicht, dass niemand die Datei geändert hat: Wer in diesen Ordner schreiben darf, kann dort ein anderes Programm ablegen.
- Stimme nur zu, wenn du gerade selbst etwas in qfiles angefordert hast. Kommt das Fenster ohne das, lehne ab: Es stammt dann nicht von qfiles, egal welcher Name dort steht.

# Mit einem anderen Konto

Ist dein Konto kein Administrator, will das Fenster Namen und Passwort eines Kontos, das einer ist. Danach fragt nur Windows, nur dort: qfiles fragt nie danach und erfährt beides nie. Ist der Administratorschutz an, nimmt Windows für diese Rechte ein eigenes Konto, auch wenn du Administrator bist.

- Alles, was qfiles mit diesen Rechten tut, läuft dann unter dem anderen Konto. Was dabei entsteht, gehört diesem Konto oder den Administratoren, und protokolliert Windows Zugriffe, steht dort dieses Konto.
- Wer hier ein Administratorkonto angibt, vertraut deinem Konto und der Datei von qfiles alle Dateien dieses Geräts an, solange die Rechte gelten. Der übliche Ordner von qfiles gehört deinem Konto, und jedes Programm darunter kann die Datei ändern. Sicherer ist ein Ordner, in den nur Administratoren schreiben dürfen.
- Wie lange die Rechte gelten, was die Kopfzeile zeigt und wie du sie beendest, bleibt gleich.

# Wie lange es gilt

- Die Einstellungen legen fest, wie lange die Rechte offen bleiben: für jede Operation, für einige Minuten oder bis qfiles endet. Eine Änderung zählt ab der nächsten Frage.
- Solange sie offen sind, zeigt die Kopfzeile `Administratorrechte` mit der Zeit, die bleibt, und qfiles nutzt sie überall, wo deine eigenen nicht reichen. {sudo.end} beendet sie, {sudo.end.all} ebenso. Eine laufende Operation kommt noch zum Ende, eine neue fragt wieder.
- Löschen mit diesen Rechten nutzt nie den Papierkorb. qfiles sagt das und löscht erst endgültig, wenn du zustimmst.

# Was die Rechte bekommt

Ein zweiter Prozess von qfiles ohne Fenster, der nur Dateien für das qfiles liest und ändert, das ihn gestartet hat, und mit ihm endet. Kein Editor, kein Befehl und keine Suche bekommt diese Rechte.

Ein schädliches Programm, das schon unter deinem Konto oder ohne Administratorrechte unter dem anderen läuft, kann sich nicht einfach einklinken. Unter deinem Konto kann es aber qfiles steuern und so an diese Rechte kommen, sobald du zugestimmt hast. Davor kann qfiles sie nicht schützen. Bei sudo auf anderen Systemen ist es genauso.

# Wenn es nicht geht

- **Das andere Konto kann qfiles nicht öffnen:** Das passiert, wenn `qfiles.exe` auf einem Laufwerk im Netz liegt. Installiere es auf einem Laufwerk dieses Geräts.
- **Ein Laufwerk, das nur du verbunden hast:** Der Prozess mit Administratorrechten sieht es nicht, etwa ein Netzlaufwerk mit eigenem Buchstaben. qfiles sagt dann, dass der Eintrag fehlt.
- **Windows gibt keine Administratorrechte:** Das Konto, das zugestimmt hat, hat keine, oder eine Richtlinie dieses Geräts verbietet die Frage. Wende dich an den, der es verwaltet.
- **Eine SSH-Sitzung auf diesem Gerät:** Windows kann sein Fenster dort nicht zeigen, und qfiles sagt das. Hat die Sitzung schon alle Rechte, braucht sie kein Fenster.
- **qfiles wurde als Administrator gestartet:** Es fragt nie, und in der Kopfzeile steht `Du bist Administrator`. Alles darin hat dann diese Rechte. Starte es also nur so, wenn es sein muss.
