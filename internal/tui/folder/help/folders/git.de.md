---
title: Projekte und Klonen
keywords: [Git, Klonen, Projekt, Anheften, Repository, URL, Submodule]
---
# Projekte und Git

- In einem Git-Repository steht der Branch neben dem Pfad. Ein Klick darauf öffnet das Projekt, und ein Zeichen vor dem Namen zeigt den Status: `M` geändert, `+` neu, `!` im Konflikt, `i` ignoriert. Ein Ordner zeigt den stärksten Status seines Inhalts.
- {reload} fragt Git erneut. qfiles nutzt das `git` des Hosts, schreibt nichts und führt keinen Code aus dem Repository aus. Dateien, die ein Textfilter wie Git LFS umwandelt, können deshalb als geändert erscheinen.
- qfiles bietet einmal an, ein gefundenes Projekt anzuheften. Die Einstellungen schalten das ab.

# Anheften

- {folder.pin} öffnet ein Formular, um das Projekt dieses Ordners anzuheften. Es zeigt den Ordner und die darin gefundenen Repositorys. Gib dem Projekt einen Namen und hefte es mit {save} an.
- In einem angehefteten Projekt fragt dieselbe Taste, ob die Anheftung gelöst werden soll: {confirm} löst sie, {back} behält sie. Der Ordner und alles darin bleiben.
- `rename project` unter {command} öffnet dasselbe Formular, um dem angehefteten Projekt einen anderen Namen zu geben.

# Ein Repository klonen

- {folder.clone} klont ein Git-Repository auf den Host dieses Ordners. Füge die URL ein: `https://`, `ssh://` oder `user@host:pfad`.
- Das Formular hat die URL, den Ordner, den Namen und den Host. Der Ordner kommt aus den Einstellungen, der Name aus der URL. Beides lässt sich ändern, und Vorhandenes wird nie ersetzt. Eine URL in der Zwischenablage wird für das leere Feld angeboten.
- {save} oder der Knopf startet es. Passt eine URL nicht, sagt es das unter dem Feld.
- Geklont wird als Auftrag im Hintergrund. Danach ist das Projekt angeheftet und öffnet sich in einem neuen Tab. Nach einem Abbruch bleibt nichts zurück.
- Ein Passwort in der URL gilt nur für dieses Klonen. qfiles zeigt und speichert es nicht. Muss Git danach fragen, klone in einer Shell.
- Submodule werden nicht geholt.
