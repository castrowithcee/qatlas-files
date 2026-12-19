---
title: Mehrere Einträge umbenennen
keywords: [umbenennen, Namen, Liste, Serie, Nummer, tauschen, ersetzen, regulärer Ausdruck, rückgängig]
---
# Ein Name je Zeile

- Wähle in einem Ordner mehrere Einträge aus und drücke {rename}. Dieser Tab öffnet sich mit ihren Namen, einem je Zeile.
- Ändere die Namen als Text. Alles aus dem Editor geht, auch {editor.find} mit {editor.replace}, {editor.replaceall} und regulären Ausdrücken ({editor.regexp}).
- Jede Zeile gehört zu einem Eintrag, darum müssen Zahl und Reihenfolge bleiben. Die Zeile ganz oben zeigt den Ordner des Eintrags und seinen bisherigen Namen.
- Liegen die Einträge in mehreren Ordnern, steht der Ordner neben jedem Namen. Er lässt sich nicht ändern, und jeder Eintrag bleibt in seinem Ordner.
- Ein Zeichen, das in keine Zeile passt, etwa ein Zeilenumbruch, erscheint als `_`. Solange du seine Zeile nicht änderst, bleibt ein solcher Name, wie er ist.

# Prüfung und Vorschau

- {save} prüft alle Namen. Über der Liste steht jede Zeile, deren Name fehlt, nicht erlaubt, doppelt oder vergeben ist. Bis alle stimmen, passiert nichts.
- Danach zeigt eine Vorschau den alten und den neuen Namen jedes Eintrags, der sich ändert. {confirm} benennt sie um, {back} führt zurück zur Liste.
- Einträge können ihre Namen tauschen oder in einer Reihe weitergeben, etwa `a` nach `b` und `b` nach `a`.

# Wenn etwas schiefgeht

- Nichts wird je ersetzt. Ein Eintrag, den etwas anderes seit dem Öffnen der Liste geändert hat, behält seinen Namen.
- Ein Dialog nennt die Einträge, die ihren Namen behalten haben, mit dem Grund, und die umbenannten. Der Bereich Aufträge kann den Rest erneut versuchen.
- Ein Tausch braucht für einen Moment einen Zwischennamen. Geht gerade dann der Host verloren, nennt ihn der Dialog. Ein neuer Versuch oder Rückgängig gibt dem Eintrag wieder einen richtigen Namen.
- {folder.undo} im Ordner bringt alle alten Namen auf einmal zurück.
