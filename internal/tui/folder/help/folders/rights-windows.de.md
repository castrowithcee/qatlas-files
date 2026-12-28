---
title: Rechte unter Windows
keywords: [Windows, Rechte, Besitzer, Zugriffsliste, ACL, Vererbung, schreibgeschützt, versteckt, System, Vollzugriff, verweigern, icacls]
---
# Rechte unter Windows

Windows führt für jeden Eintrag einen Besitzer, Attribute und eine Zugriffsliste statt der Rechte von Unix. {folder.attributes} zeigt und ändert sie für die ausgewählten Einträge. Links bleiben außen vor.

- Wo sich die ausgewählten Einträge unterscheiden, sagt es das Formular. Was du nicht anfasst, bleibt, wie es ist.
- Die Vorschau zeigt dieselbe Liste ohne das Formular.

# Besitzer und Attribute

- `Attribute` sind schreibgeschützt, versteckt und System.
- `Besitzer` nimmt den Namen eines Kontos, etwa `PC\ich`, `ich` oder `VORDEFINIERT\Benutzer`, und schlägt einige vor. Leer bleibt der Besitzer, wie er ist. Einen Namen, den Windows nicht kennt, lehnt das Formular unter seinem Feld ab.
- `Inhalt`, wo Ordner gewählt sind, ändert alles in den Ordnern genauso.

# Die Zugriffsliste

Jeder Eintrag erlaubt oder verweigert einem Konto etwas. Was verweigert ist, zählt vor dem, was erlaubt ist.

- `Lesen` heißt lesen, Programme starten und Ordner betreten. `Ändern` nimmt Schreiben und Löschen dazu. `Vollzugriff` nimmt dazu, diese Rechte und den Besitzer zu ändern.
- `Eintrag` ist einer, den die Datei oder der Ordner selbst hat. Wähle eine andere Stufe, Erlauben oder Verweigern, oder `entfernen`. Die Zeile darunter zeigt, was er jetzt ist.
- `Geerbt` kommt vom Ordner darüber und lässt sich hier nicht ändern. Ändere ihn in diesem Ordner oder schalte die Vererbung aus.
- `eigene` steht für feinere Rechte als diese Stufen oder für einen Eintrag mit einer Bedingung. Er bleibt genau so, bis du für diesen einen Eintrag etwas anderes wählst.
- `nur einige` steht hinter einem Eintrag, den nicht alle ausgewählten haben. Wählst du für ihn eine Stufe, bekommen sie alle.
- Bei einem Ordner gilt ein Eintrag auch für alles darin, wenn nichts anderes dahinter steht.

# Vererbung

- `an` übernimmt die Einträge des Ordners darüber, jetzt und später.
- `aus, Einträge behalten` übernimmt nichts mehr und macht die geerbten Einträge zu eigenen, die du dann ändern kannst.
- `aus, Einträge verwerfen` übernimmt nichts mehr und lässt nur die eigenen Einträge.
- Was in einem Ordner liegt und von ihm erbt, folgt einer Änderung des Ordners von selbst, auch ohne `Inhalt`. Mit `Inhalt` gilt das Ausschalten nur für die ausgewählten Einträge selbst, das Einschalten auch für alles darin.

# Ein neuer Eintrag

`Konto` nimmt einen Namen oder mehrere mit einem `;` dazwischen. Sie bekommen alle die Rechte aus dem Feld darunter. Eine Änderung mehrerer Einträge auf einmal ist ein Auftrag.

# Bevor es losgeht

- {save} oder `Anwenden` startet die Änderung als Auftrag. Mit `Inhalt` sagt zuerst eine Frage, wie viele Ordner und Dateien das sind.
- Wo du selbst das Recht verlierst, Einträge zu lesen, zu ändern oder ihre Rechte zu vergeben, sagt eine eigene Frage, wie viele es sind und welcher der erste ist. {back} ändert nichts.
- {folder.undo} nimmt die ganze Änderung zurück. Hast du deinen Zugriff verloren, kann Windows das ablehnen.
