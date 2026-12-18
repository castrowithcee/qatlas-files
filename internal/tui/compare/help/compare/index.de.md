---
title: Dateien vergleichen
keywords: [Vergleich, Diff, Unterschied, zwei Dateien, Zeilenenden, BOM, binär]
---
# Zwei Dateien nebeneinander

- {folder.compare} im Ordner vergleicht zwei Dateien und öffnet diesen Tab. Sie können auf verschiedenen Hosts liegen. Geändert wird nichts.
- Die zwei Zeilen oben nennen die Dateien. Zeilen mit `-` stehen nur in der ersten, Zeilen mit `+` nur in der zweiten. In einem breiten Terminal stehen beide nebeneinander.
- Gleiche Zeilen weit weg von einem Unterschied fehlen.
- Die Pfeiltasten, {page.up} und {page.down} bewegen die Ansicht. {compare.next} und {compare.prev} gehen zum nächsten und zum vorigen Unterschied.
- {reload} liest beide Dateien noch einmal. {back} bricht einen Vergleich ab, der zu lange dauert.

# Was keine Zeilen hat

- Bei Dateien, die kein Text oder größer als 8 MiB sind, sagt der Tab, ob sie gleich sind, und sonst, welches Byte sich zuerst unterscheidet.
- Unterscheiden sich Zeilenenden oder eine Byte-Reihenfolge-Marke am Anfang (BOM), nennt der Tab das. Die Zeilen vergleicht er dann ohne sie.

# Suchen

- {search} fragt in einem Formular nach einem Text. {save} geht zum nächsten Treffer in den gezeigten Zeilen, und ein leerer Text beendet die Suche. Groß- und Kleinschreibung ist gleich. {back} schließt das Formular.
- Solange gesucht wird, gehen {compare.next} und {compare.prev} durch die Treffer. {back} beendet die Suche.
