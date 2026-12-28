---
title: Commits und Branches vergleichen
keywords: [Git, Vergleich, Diff, Commits, Branches, Tags, gemeinsame Basis, Seiten tauschen]
---
# Zwei Stände

- {project.compare} vergleicht im Verlauf zwei Commits. Kreuze sie mit {toggle} an. Der weiter unten in der Liste ist die alte Seite, und {project.swap} tauscht die Seiten. Ist nur ein Commit angekreuzt oder markiert, wird er mit dem Stand verglichen, der ausgecheckt ist.
- {project.branches} listet die Branches. {project.compare.branch} vergleicht dort den markierten Branch mit dem, der ausgecheckt ist. {enter} wechselt weiterhin zu ihm.
- Der Tab zeigt oben beide Seiten mit ihren Commits, die Dateien, die sich unterscheiden, mit den hinzugefügten und entfernten Zeilen, und den Vergleich der markierten Datei wie bei einem einzelnen Commit. {enter} vergleicht sie in einem eigenen Tab.

# Seit der gemeinsamen Basis oder voller Unterschied

- Zwei Branches zeigen, was die neue Seite seit ihrer gemeinsamen Basis geändert hat, so wie ein Pull Request sie zeigt. Der Befehl `merge base` wechselt zum vollen Unterschied beider Seiten und zurück, und oben steht, was gilt.
- Zwei Commits zeigen immer ihren vollen Unterschied.
- Haben die Branches keinen gemeinsamen Vorfahren, oder ist der Klon flach und ohne den Verlauf, der ihn enthielte, sagt es die Kopfzeile und zeigt den vollen Unterschied.
- Ein Branch, den es nicht mehr gibt, oder ein Name ohne Commit zeigt statt der Dateien eine Meldung mit seinem Namen. {reload} liest beide Seiten neu.
