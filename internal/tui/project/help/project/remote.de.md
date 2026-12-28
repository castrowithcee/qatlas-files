---
title: Branches und Remotes
keywords: [Git, Branch, wechseln, neuer Branch, Fetch, Pull, Push, Remote, Upstream, Zugangsdaten]
---
# Branches

- {project.branches} listet die Branches hier und auf dem Remote. {enter} wechselt zum markierten, und ein Branch vom Remote bekommt hier einen, der ihm folgt. {back} schließt die Liste. Ein Klick wechselt sofort, deshalb öffnen hier nur ein Rechtsklick oder ein Klick mit `alt` das Kontextmenü, langes Drücken nicht.
- {project.compare.branch} vergleicht den markierten Branch mit dem, der ausgecheckt ist. Siehe die Seite zum Vergleichen von Commits und Branches.
- {new} fragt nach einem Namen. {enter} legt den Branch am letzten Commit an und wechselt dorthin.
- Geänderte Dateien kommen mit. Ginge bei einem Wechsel eine Änderung verloren, lehnt Git ab, und ein Hinweis nennt die Dateien und was Git sagte. {back} schließt ihn.

# Fetch, Pull und Push

- {project.fetch} holt, was auf allen Remotes neu ist, und ändert nichts bei dir. {project.pull} bringt es in deinen Branch, und {project.push} bringt deine Commits auf das Remote. Der erste Push eines neuen Branches legt ihn auch dort an.
- Alle drei laufen im Hintergrund. Der Bereich Aufträge zeigt, was Git meldet, und bricht sie ab.
- Ein Pull folgt den Einstellungen von Git. Haben beide Seiten neue Commits und sagt keine Einstellung, wie sie zusammenkommen, ändert sich nichts.
- Ein Push überschreibt nie.

# Wenn Git ablehnt

Eine Frage nennt das Repository und was Git sagte. Sie erscheint nur, solange der Tab vorn liegt.

- Hat das Remote nach einem Push abgelehnt, weil es Commits hat, die dir fehlen, holt `Fetch` sie. Danach Pull und Push erneut.
- Sonst öffnet `Shell öffnen` eine Shell im Repository. Git nutzt die Zugangsdaten, die es auf dem Host hat, qfiles fragt sie nicht ab und speichert sie nicht, und in einer Shell kann Git fragen.
- `Zurück` schließt die Frage und lässt alles, wie es ist.
