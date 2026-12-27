---
title: Editor
keywords: [Bearbeiten, Text, Speichern, sudo, Konflikt, Kodierung, neue Datei, Rückgängig, Ersetzen, Speichern unter, Neu laden]
---
# Schreiben

- Jeder Buchstabe ist hier Text. Alles andere erreichst du über Funktionstasten und die Aktionsleiste oben. {keys.f4} zeigt die Aktionen und {help.f9} diese Seite.
- {next} rückt ein und {previous} nimmt eine Einrückung weg, auch für mehrere ausgewählte Zeilen. Die Einrückung folgt der Datei.
- {editor.undo} nimmt eine Änderung zurück und {editor.redo} holt sie wieder.
- Umschalt mit den Pfeiltasten oder Ziehen mit der Maus wählt aus. {editor.selectall} wählt alles aus, {editor.copy} kopiert, {editor.cut} schneidet aus, `ctrl+v` fügt das zuletzt Kopierte ein, und dein Terminal fügt seine Zwischenablage ein.
- {editor.find} sucht. {editor.nextmatch} und {editor.prevmatch} gehen durch die Treffer, {editor.replace} und {editor.replaceall} ersetzen sie. {back} beendet die Suche.
- {tab.close} schließt den Tab und fragt vorher bei ungespeicherten Änderungen.

# Speichern

- {save} schreibt den Text in seine Datei. Besitzer, Rechte und Links bleiben. Auch Zeilenenden, eine Byte Order Mark und ein fehlender letzter Zeilenumbruch bleiben, wie sie sind.
- Fehlt dir das Recht, fragt qfiles nach sudo, unter Windows nach Administratorrechten. In einem Systemordner wie `/etc` warnt es vorher.
- Scheitert das Speichern, bleibt dein Text hier und gilt als ungespeichert. Der Grund steht darüber.

# Speichern unter und neue Datei

- {editor.saveas} fragt nach einem Pfad auf demselben Host und speichert den Text dort. Das Formular schlägt beim Tippen Dateien vor und lehnt einen Ordner, einen Namen ohne Datei und eine Datei ab, die ein anderer Tab bearbeitet. `Speichern` oder {save} macht mit der neuen Datei weiter.
- Eine Datei, die es schon gibt, wird nicht unbemerkt ersetzt: qfiles zeigt zuerst, was sich unterscheidet, und fragt, siehe unten.
- {editor.new}, hier oder in einem Ordner, fragt ebenso nach einem Pfad. `Beginnen` öffnet einen leeren Text, und eine vorhandene Datei öffnet sich, wie sie ist. Die neue Datei gibt es, sobald du speicherst.

# Wenn sich die Datei geändert hat

- qfiles überschreibt nie, was inzwischen etwas anderes geschrieben hat. Es zeigt die Zeilen, die sich unterscheiden, `-` nur in der Datei und `+` nur in deinem Text, und fragt.
- `Überschreiben` ersetzt die Datei durch deinen Text. `Neu laden, meine verwerfen` liest die Datei erneut und wirft deine Änderungen weg. `Speichern unter` schreibt unter einen anderen Namen.
- `Neu laden, meine verwerfen` gibt es nur für die Datei dieses Tabs und nur, solange sie Text ist, den der Editor nimmt. Ist die Datei verschwunden, legt `Neu anlegen` sie mit dir als Besitzer neu an. Ist sie inzwischen zu groß oder keine reguläre Datei, kann qfiles sie nicht vergleichen, und es bleibt nur `Speichern unter`.
- Deine Antwort gilt für die Datei, wie du sie gesehen hast. Ändert sie sich noch einmal, fragt qfiles erneut.

# Neu laden

{reload} unter {keys.f4} liest die Datei erneut. Hast du ungespeicherte Änderungen, fragt es zuerst: {confirm} wirft sie weg und liest die Datei, {back} behält sie.

# Was sich hier öffnet

Der Editor nimmt UTF-8-Text bis 8 MiB. Alles andere zeigt der Viewer, als Bytes, wo es kein Text ist.
