---
title: Ungesicherte Änderungen
keywords: [ungesichert, Wiederherstellung, wiederherstellen, vergleichen, verwerfen, Tresor]
---
# Wenn qfiles abbricht

- qfiles sichert deine ungespeicherten Änderungen auf diesem Gerät, spätestens zwei Sekunden nach dem Tippen. Endet es ohne dich, etwa nach einer abgebrochenen SSH-Sitzung, zeigt der nächste Start sie in einer Liste. Der Bereich Ungesichert zeigt die Liste jederzeit.
- Nichts verschwindet von selbst.
- Der Text einer Datei, die nur root lesen darf, kommt verschlüsselt in den Tresor, auch wenn der gesperrt ist. Beim Wiederherstellen öffnest du ihn. Ohne Tresor sichert qfiles so einen Text nicht und sagt es darüber.
- Sobald du speicherst oder verwirfst, ist die Sicherung weg.

# Die Liste

Der Bereich Ungesichert listet sie mit Datei, Ordner, Host und Zeit.

- {unsaved.restore} öffnet die Datei in einem Tab mit deinem Text. Es ist noch nichts gespeichert, und ein Tab, der schon andere ungespeicherte Änderungen hat, bleibt unberührt.
- {unsaved.compare} öffnet einen Hinweis mit den Zeilen, die sich unterscheiden, `-` nur in der Datei und `+` nur im ungespeicherten Text. Sind beide gleich, sagt er das. {back} schließt ihn.
- {delete} fragt zuerst: {confirm} gibt den Text endgültig auf und lässt die Datei, wie sie ist, {back} behält ihn.
