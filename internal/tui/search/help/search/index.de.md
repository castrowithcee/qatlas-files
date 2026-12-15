---
title: Dateien finden
keywords: [Finden, Suche, unscharf, Name, ignoriert, versteckt]
---
# Nach Namen suchen

- {filter} in einem Ordner findet Dateien und Ordner darunter. Treffer erscheinen, während qfiles noch liest, die besten zuerst.
- Die Buchstaben eines Wortes müssen nur in ihrer Reihenfolge vorkommen: `cfg` findet `config.go`. Mehrere Wörter müssen alle passen, und ein Wort mit `/` nennt auch Ordner.
- {up} und {down} bewegen sich in den Treffern, während du tippst. {next} geht zur Liste, in der Buchstaben wieder Tasten sind, und {search} geht zurück.
- {back} bricht das Lesen eines großen Ordners ab. Was bis dahin gefunden ist, bleibt.

# Treffer

- {enter} öffnet den markierten Treffer in diesem Tab und {tab.new} in einem neuen. {search.folder} zeigt ihn in seinem Ordner.
- {search.preview} blendet die Vorschau ein oder aus. Sie braucht ein breites Terminal.

# Was fehlt

- {search.hidden} nimmt Einträge auf, deren Name mit einem Punkt beginnt.
- {search.all} nimmt auf, was Git ignoriert, dazu `.git`, `node_modules` und ähnliche Ordner. Für das Erste muss Git auf dem Host sein.
- Links erscheinen, aber qfiles folgt ihnen nie. Es durchsucht höchstens eine Million Einträge und sagt es, wenn es mehr sind.
