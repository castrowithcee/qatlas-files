---
title: Dateien finden
keywords: [Finden, Suche, unscharf, Name, ignoriert, versteckt, Text, Inhalt, grep, regulärer Ausdruck]
---
# Nach Namen suchen

- {search.find} in einem Ordner findet Dateien und Ordner darunter. Treffer erscheinen, während qfiles noch liest, die besten zuerst.
- Die Buchstaben eines Wortes müssen nur in ihrer Reihenfolge vorkommen: `cfg` findet `config.go`. Mehrere Wörter müssen alle passen, und ein Wort mit `/` nennt auch Ordner.
- {up} und {down} bewegen sich in den Treffern, während du tippst. {next} geht zur Liste, in der Buchstaben wieder Tasten sind, und {search} geht zurück.
- {back} bricht das Lesen eines großen Ordners ab. Was bis dahin gefunden ist, bleibt.

# Treffer

- {enter} öffnet den markierten Treffer in diesem Tab und {tab.new} in einem neuen. {search.folder} zeigt ihn in seinem Ordner.
- {info} blendet die Vorschau ein oder aus. Sie braucht ein breites Terminal.

# Was fehlt

- {search.hidden} nimmt Einträge auf, deren Name mit einem Punkt beginnt.
- {search.all} nimmt auf, was Git ignoriert, dazu `.git`, `node_modules` und ähnliche Ordner. Für das Erste muss Git auf dem Host sein.
- Links erscheinen, aber qfiles folgt ihnen nie. Es durchsucht höchstens eine Million Einträge und sagt es, wenn es mehr sind.

# Text in Dateien suchen

- {search.content} in einem Ordner öffnet ein Formular und findet den Text in den Dateien darunter. Jede Zeile mit einem Treffer steht unter dem Namen ihrer Datei.
- Das Formular hat den Text, der nicht leer sein darf, die Dateien, in denen gesucht wird, und drei Optionen: regulärer Ausdruck, Groß- und Kleinschreibung beachten und ganze Wörter. Die Dateien nehmen Muster: `*.conf *.yaml` nimmt diese, `!alt*` lässt Dateien aus, und ein Muster mit `/` gilt für den Pfad unter dem Ordner. Ein ungültiges Muster wird unter seinem Feld abgelehnt. {save} startet die Suche, {back} schließt das Formular.
- {enter} öffnet die Datei an der Fundstelle in einem neuen Tab. {search} ändert die Suche, und {back} bricht sie ab. Was bis dahin gefunden ist, bleibt.
- Dateien mit anderem Inhalt als Text fehlen, ebenso Zeilen über einem Megabyte. Nach 10.000 Treffern hält die Suche an.

# Womit qfiles sucht

- qfiles nimmt `rg`, wenn der Host es hat. Das steht in der Zeile unter dem Text. Sonst durchsucht qfiles die Dateien dieses Geräts selbst, und auf anderen Hosts sucht `grep`. Für eine Suche kopiert qfiles keine Datei auf dieses Gerät.
- Einfachen Text finden alle drei gleich, nur liest `grep` eine Datei nicht über einen Treffer in einer Zeile hinaus, die kein UTF-8 ist.
- Reguläre Ausdrücke unterscheiden sich. qfiles und `rg` kennen `\d` für eine Ziffer und `.*?` für den kürzesten Treffer. `grep` folgt der erweiterten POSIX-Syntax: Schreib dort `[0-9]` und erwarte den längsten Treffer. Keines sucht über das Ende einer Zeile hinaus. Verweise wie `\1` gehen nur mit `grep`.
