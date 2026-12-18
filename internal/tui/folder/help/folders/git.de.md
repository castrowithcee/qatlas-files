---
title: Projekte und Klonen
keywords: [Git, Klonen, Projekt, Anheften, Repository, URL, Submodule, GitHub, GitLab, Gitea, Forgejo, Codeberg, SSH-Schlüssel, HTTPS]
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

- {folder.clone} klont ein Git-Repository auf den Host dieses Ordners. Mit einem Konto bei einem Git-Host zeigt es deine Repositorys, siehe unten. Sonst fragt es nach einer URL: `https://`, `ssh://` oder `user@host:pfad`.
- Das Formular hat die URL, den Ordner, den Namen und den Host. Der Ordner kommt aus den Einstellungen, der Name aus der URL. Beides lässt sich ändern, und Vorhandenes wird nie ersetzt. Eine URL in der Zwischenablage wird für das leere Feld angeboten.
- {save} oder der Knopf startet es. Passt eine URL nicht, sagt es das unter dem Feld.
- Geklont wird als Auftrag im Hintergrund. Danach ist das Projekt angeheftet und öffnet sich in einem neuen Tab. Nach einem Abbruch bleibt nichts zurück.
- Ein Passwort in der URL gilt nur für dieses Klonen. qfiles zeigt und speichert es nicht. Muss Git danach fragen, klone in einer Shell.
- Submodule werden nicht geholt.

# Repositorys deiner Konten

- Die Liste enthält die Repositorys aller deiner Konten bei GitHub, GitLab, Codeberg, Forgejo und Gitea, auch die deiner Organisationen und Gruppen, zuletzt geänderte zuerst. Tippen filtert, {enter} nimmt den markierten Eintrag, und {back} schließt die Liste.
- Bei gesperrtem Tresor fehlen die Repositorys. Der Eintrag dafür öffnet ihn. Ohne Konto führt {folder.clone.repos} im Formular zum Anlegen eines Kontos.
- Der Status nennt, was privat, ein Fork oder archiviert ist. `geklont` steht an einem Repository, das dieser Host schon hat: unter den dort angehefteten Projekten oder bis zu zwei Ebenen unter dem Ordner für Klone.
- `URL eingeben` oder eine eingefügte URL führt zum Formular. Dort führt {folder.clone.repos} zurück zur Liste.
- Das Formular ist ausgefüllt. `Über` wechselt zwischen SSH und HTTPS, und die letzte Wahl gilt weiter.
- Ist ein Git-Host nicht erreichbar, steht das über der Liste, und die anderen laden weiter. Nach zu vielen Anfragen nennt er die Wartezeit. Der Eintrag in seiner Gruppe fragt erneut.

# Wenn die Anmeldung fehlschlägt

- Das Token eines Kontos holt nur die Liste. Es geht nie an einen Host oder an Git. Der Host des Ordners klont mit seiner eigenen Anmeldung.
- Für SSH erzeuge auf diesem Host mit `ssh-keygen` einen Schlüssel und hinterlege den Inhalt seiner `.pub`-Datei bei den SSH-Schlüsseln deines Kontos beim Git-Host. Führe dort einmal `ssh -T -l git github.com` mit dem Namen deines Git-Hosts aus, um ihm zu vertrauen und den Schlüssel zu prüfen.
- Für HTTPS braucht Git auf diesem Host einen Credential Helper, der die Anmeldung kennt.
