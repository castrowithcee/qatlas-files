---
title: Eigener Editor und Öffnen mit
keywords: [externer Editor, EDITOR, VISUAL, micro, nano, vi, Öffnen mit, Programm, Kopie, config]
---
# Dein eigener Editor

- **Standardeditor** in den Einstellungen legt fest, ob sich eine Datei hier oder in deinem externen Editor öffnet. Das ist der Befehl aus den Einstellungen, sonst `VISUAL`, sonst `EDITOR`, sonst das erste vorhandene Programm aus micro, nano und vi.
- Der Editor arbeitet an einer privaten Kopie auf diesem Gerät, auch bei einer Datei auf einem Host oder einer, die sudo braucht. Endet er, schreibt qfiles die Änderung zurück, fragt bei Bedarf nach sudo und überschreibt nie, was etwas anderes inzwischen geschrieben hat. Bis dahin stehen deine Änderungen nur in der Kopie.
- Scheitert das Speichern, öffnet sich dein Text hier und gilt als ungespeichert. Endet der Editor mit einem Fehler, etwa nach `:cq` in vim, bleibt die Datei, wie sie war.
- Kein Programm läuft mit sudo. Nur wenn du als root angemeldet bist, läuft auch dein Editor als root.
- Die Kopie einer Datei, die nur root lesen darf, liegt im Arbeitsspeicher. macOS hat dafür keinen Ordner, deshalb öffnet sich so eine Datei dort hier. Ein Editor, den qfiles nicht kennt, kann einen eigenen Verlauf führen.
- Ein Editor mit eigenem Fenster muss warten, bis du die Datei schließt, etwa `code --wait`.

# Unter Windows

- Ohne Einstellung, `VISUAL` und `EDITOR` ist Notepad dein externer Editor. Ein Editor der Konsole übernimmt das Terminal, ein Programm mit eigenem Fenster läuft neben qfiles.
- Die Liste bietet zusätzlich `Standardprogramm von Windows`, das die Datei wie ein Doppelklick öffnet. qfiles kann nicht erkennen, wann du dort fertig bist, und fragt deshalb: erst speichern, dann `Übernehmen`. Dateien, die Windows ausführen oder installieren würde, etwa `.exe`, `.bat`, `.ps1`, `.vbs`, `.lnk`, `.msi` oder `.reg`, werden abgelehnt.
- Ein Befehl nennt eine `.exe`- oder `.com`-Datei, aus dem `PATH` oder mit vollem Pfad, mit Leerzeichen in Anführungszeichen: `"C:\Program Files\Notepad++\notepad++.exe" -multiInst`. `.cmd`- und `.bat`-Dateien werden abgelehnt, weil sie den Dateinamen als Befehl läsen.
- Die Kopie liegt in deinem Temp-Ordner, den nur du und Windows lesen können. Einen Ordner im Arbeitsspeicher gibt es nicht. Hält ein Programm sie noch fest, sagt qfiles das und versucht beim Beenden noch einmal, sie zu entfernen.
- Dein Editor kann eigene Sicherungen oder einen Verlauf führen.

# Die Liste der Programme

{openwith} in einem Ordner oder im Viewer listet, worin sich die Datei öffnen lässt: der Editor von qfiles, dein externer Editor und die Programme aus `config.yaml`, die zum Namen passen. {enter} öffnet sie dort.

# Solange ein Programm die Datei hat

- Endet ein Programm sofort, weil ein anderes Fenster die Datei zeigt, erscheint die Frage `Übernehmen`. Speichere zuerst in diesem Fenster, dann liest {confirm} die Änderungen ein. {back} entfernt die Kopie.
- Schlägt das Speichern der Änderungen fehl, nennt eine Frage den Grund. `Erneut speichern` versucht es noch einmal, und {back} verliert deine Änderungen. Hat sich die Datei inzwischen geändert, bietet sie stattdessen `Überschreiben` an.

# Programme aus der Einstellungsdatei

Eine Datei bis 64 MiB öffnet sich darin, und qfiles schreibt die Änderungen auf dieselbe Weise zurück.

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
- Neben einem Programm mit eigenem Fenster läuft qfiles weiter.
