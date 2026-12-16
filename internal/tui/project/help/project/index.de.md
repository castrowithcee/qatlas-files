---
title: Projekte und Commits
keywords: [Git, Projekt, Änderungen, Diff, Vergleich, Vormerken, Zurücknehmen, Commit, Amend, Hook, Konflikt, Branch, Wechseln, Fetch, Pull, Push, Remote, Upstream]
---
# Was die Liste zeigt

- {project} öffnet in einem Ordner sein Projekt: das angeheftete oder das, das qfiles dort findet.
- Jedes Git-Repository des Projekts steht mit seinem Branch da. `↑` zählt Commits, die dem Remote fehlen, und `↓` die, die dir fehlen.
- Darunter stehen die Dateien im Konflikt, vorgemerkte, geänderte und neue. Eine Datei kann vorgemerkt und danach wieder geändert sein.
- {reload} fragt Git erneut. Das Ansehen führt keinen Code aus einem Repository aus.

# Vergleichen

- Auf einem breiten Bildschirm steht die markierte Datei neben der Liste. {next} wechselt hin und zurück.
- {enter} oder ein zweiter Klick vergleicht die Datei in einem eigenen Tab. Reicht der Platz, stehen beide Seiten nebeneinander.
- {edit} öffnet die Datei selbst.

# Vormerken

- {project.stage} merkt die markierte Datei vor oder nimmt sie zurück, wenn sie vorgemerkt ist. Mit angekreuzten Dateien gilt das für alle diese, auf einer Überschrift für alles darunter. Solange eine davon nicht vorgemerkt ist, merkt es alle vor.
- {toggle} oder ein Klick auf das Kästchen kreuzt eine Datei an.
- Eine Datei im Konflikt vorzumerken heißt, dass der Konflikt gelöst ist.
- In einem Vergleich wählt {toggle} oder ein Klick eine Zeile aus und auf der Zeile mit `@@` den ganzen Abschnitt. {project.stage} merkt dann nur diese Zeilen vor oder nimmt vorgemerkte zurück. Ohne Auswahl gilt das für den markierten Abschnitt. Die Datei selbst bleibt, wie sie ist.
- {delete} verwirft nach einer Rückfrage, was in einer Datei nicht vorgemerkt ist. Ihr Inhalt geht vorher in den Papierkorb ihres Hosts.

# Branches

- {project.branches} listet die Branches hier und auf dem Remote. {enter} wechselt zum markierten, und ein Branch vom Remote bekommt hier einen, der ihm folgt.
- {new} erstellt einen Branch am letzten Commit und wechselt dorthin.
- Geänderte Dateien kommen mit. Ginge bei einem Wechsel eine Änderung verloren, lehnt Git ab und nennt die Dateien.

# Fetch, Pull und Push

- {project.fetch} holt, was auf allen Remotes neu ist, und ändert nichts bei dir. {project.pull} bringt es in deinen Branch, und {project.push} bringt deine Commits auf das Remote. Der erste Push eines neuen Branches legt ihn auch dort an.
- Alle drei laufen im Hintergrund. Der Bereich Aufträge zeigt, was Git meldet, und bricht sie ab.
- Ein Pull folgt den Einstellungen von Git. Haben beide Seiten neue Commits und sagt keine Einstellung, wie sie zusammenkommen, ändert sich nichts.
- Ein Push überschreibt nie. Sind auf dem Remote Commits, die dir fehlen, bietet qfiles an, sie zu holen.
- Git nutzt die Zugangsdaten, die es auf dem Host des Repositorys hat. qfiles fragt sie nicht ab und speichert sie nicht. Fehlen sie, bietet es eine Shell im Repository an.

# Committen

- {project.commit} fragt nach der Nachricht, und {save} committet. {back} hebt die Nachricht für später auf.
- {project.amend} ändert den letzten Commit. qfiles warnt, wenn das Remote ihn schon hat.
- Hooks und Signaturen laufen wie in einer Shell, und ihre Ausgabe ist zu sehen. Ihre Fragen kann hier niemand beantworten, deshalb bietet qfiles nach einer Ablehnung eine Shell an.
