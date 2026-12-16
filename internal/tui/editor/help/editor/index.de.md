---
title: Editor
keywords: [Bearbeiten, Text, Speichern, sudo, Konflikt, Kodierung, neue Datei, Rückgängig, Ersetzen, externer Editor, EDITOR, VISUAL, micro, nano, vi, Öffnen mit, Programm]
---
# Schreiben

- Jeder Buchstabe ist hier Text. Alles andere erreichst du über Funktionstasten und die Schaltflächen unter dem Text. {keys.f4} zeigt die Aktionen und {help.f9} diese Seite.
- {next} rückt ein und {previous} nimmt eine Einrückung weg, auch für mehrere ausgewählte Zeilen. Die Einrückung folgt der Datei.
- {editor.undo} nimmt eine Änderung zurück und {editor.redo} holt sie wieder.
- Umschalt mit den Pfeiltasten oder Ziehen mit der Maus wählt aus. {editor.copy} kopiert, {editor.cut} schneidet aus, und dein Terminal fügt ein.
- {editor.find} sucht. {editor.nextmatch} und {editor.prevmatch} gehen durch die Treffer, {editor.replace} und {editor.replaceall} ersetzen sie. {back} beendet die Suche.
- {tab.close} schließt den Tab und fragt vorher bei ungespeicherten Änderungen.

# Speichern

- {save} schreibt den Text in seine Datei. Besitzer, Rechte und Links bleiben. Auch Zeilenenden, eine Byte Order Mark und ein fehlender letzter Zeilenumbruch bleiben, wie sie sind.
- Fehlt dir das Recht, fragt qfiles nach sudo. In einem Systemordner wie `/etc` warnt es vorher.
- {editor.saveas} schreibt in eine andere Datei auf demselben Host und arbeitet mit ihr weiter.
- {editor.new} beginnt hier oder in einem Ordner eine neue Datei. Es gibt sie, sobald du speicherst.
- Scheitert das Speichern, bleibt dein Text hier und gilt als ungespeichert. Der Grund steht darüber.

# Wenn sich die Datei geändert hat

- qfiles überschreibt nie von selbst, was etwas anderes inzwischen geschrieben hat. Es zeigt die Zeilen, die sich unterscheiden, und fragt: die Datei überschreiben, sie neu laden und deine Änderungen verwerfen oder unter anderem Namen speichern.
- Deine Antwort gilt für die Datei, wie du sie gesehen hast. Ändert sie sich wieder, fragt qfiles erneut.
- {reload} unter {keys.f4} lädt die Datei jederzeit neu.

# Was sich hier öffnet

- Der Editor nimmt Text in UTF-8 bis 8 MiB. Alles andere erscheint in der Ansicht, als Bytes, wenn es kein Text ist.

# Dein eigener Editor

- **Standardeditor** in den Einstellungen legt fest, ob sich eine Datei hier oder in deinem externen Editor öffnet. Das ist der Befehl aus den Einstellungen, sonst `VISUAL`, sonst `EDITOR`, sonst das erste vorhandene Programm aus micro, nano und vi.
- Der Editor arbeitet an einer privaten Kopie auf diesem Gerät, auch bei einer Datei auf einem Host oder einer, die sudo braucht. Endet er, schreibt qfiles die Änderung zurück, fragt bei Bedarf nach sudo und überschreibt nie, was etwas anderes inzwischen geschrieben hat. Bis dahin stehen deine Änderungen nur in der Kopie.
- Scheitert das Speichern, öffnet sich dein Text hier und gilt als ungespeichert. Endet der Editor mit einem Fehler, etwa nach `:cq` in vim, bleibt die Datei, wie sie war.
- Kein Programm läuft mit sudo. Nur wenn du als root angemeldet bist, läuft auch dein Editor als root.
- Die Kopie einer Datei, die nur root lesen darf, liegt im Arbeitsspeicher. macOS hat dafür keinen Ordner, deshalb öffnet sich so eine Datei dort hier. Ein Editor, den qfiles nicht kennt, kann einen eigenen Verlauf führen.
- Ein Editor mit eigenem Fenster muss warten, bis du die Datei schließt, etwa `code --wait`.

# Öffnen mit

- {openwith} bietet in einem Ordner oder in der Ansicht beide Editoren und die Programme aus `config.yaml` an, für Dateien bis 64 MiB. Ihre Änderungen schreibt qfiles genauso zurück.

```yaml
open_with:
  - name: GIMP
    command: gimp -n
    files: ["*.png", "*.jpg"]
  - name: less
    command: less
    terminal: true
    view_only: true
```

- `files` sind Muster für den Namen. Ohne sie gilt das Programm für jede Datei. `terminal` gehört zu einem Programm, das im Terminal läuft, und `view_only` zu einem, das die Datei nur zeigt, sodass nichts zurückgeschrieben wird.
- qfiles trennt den Befehl an Leerzeichen und startet ihn ohne Shell. Der Pfad der Kopie folgt dahinter.
- Neben einem Programm mit eigenem Fenster läuft qfiles weiter. Beendet es sich sofort, weil ein anderes Fenster die Datei zeigt, fragt qfiles, wann du fertig bist.

# Wenn qfiles abbricht

- qfiles sichert deine ungespeicherten Änderungen auf diesem Gerät, spätestens zwei Sekunden nach dem Tippen. Endet es ohne dich, etwa nach einer abgebrochenen SSH-Sitzung, zeigt der nächste Start sie in einer Liste. Der Bereich Ungesichert zeigt die Liste jederzeit.
- {unsaved.restore} öffnet die Datei mit deinem Text, {unsaved.compare} zeigt die Unterschiede zur Datei, und {delete} verwirft den Text. Von selbst verschwindet nichts.
- Der Text einer Datei, die nur root lesen darf, kommt verschlüsselt in den Tresor, auch wenn der gesperrt ist. Beim Wiederherstellen öffnest du ihn. Ohne Tresor sichert qfiles so einen Text nicht und sagt es darüber.
- Sobald du speicherst oder verwirfst, ist die Sicherung weg.
