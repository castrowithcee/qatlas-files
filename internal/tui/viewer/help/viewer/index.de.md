---
title: Dateien
keywords: [Ansicht, Text, Bytes, Hex, Log, Mitlaufen, Suche, groß]
---
# In einer Datei bewegen

- Die Pfeiltasten, {page.up} und {page.down} blättern. {first} und {last} gehen an den Anfang und das Ende.
- {viewer.go} geht zu einem Anteil wie `50%`, einem Byte wie `4096` oder einer Adresse wie `0x1000`.
- qfiles liest nur den Teil auf dem Bildschirm und etwas darum herum. Eine Datei jeder Größe öffnet sofort.

# Text und Bytes

- {edit} öffnet die Datei im Editor. Was der Editor nicht nehmen kann, erscheint hier.
- Text erscheint in den Farben seiner Sprache. Was kein Text ist, erscheint als Bytes mit ihrer Adresse. {viewer.hex} wechselt zwischen beidem.
- {viewer.wrap} bricht lange Zeilen um und {viewer.numbers} zeigt Zeilennummern. In einer großen Datei erscheinen sie nur so weit, wie du vom Anfang aus geblättert hast.
- Steuerzeichen erreichen nie dein Terminal. Sie erscheinen als Text, etwa `\x1b`.
- {info} zeigt Größe, Zeit, Rechte und Besitzer.

# Suchen

- {search} sucht vom oberen Bildschirmrand an in der ganzen Datei. Groß- und Kleinschreibung sind gleich.
- {viewer.next} und {viewer.prev} gehen zum nächsten und vorigen Treffer. {back} bricht eine Suche ab, die zu lange dauert.

# Logs

- {viewer.follow} geht ans Ende und zeigt, was dazukommt. Blätterst du hoch, bleibt der Bildschirm dort, bis du ans Ende zurückgehst.
- Wird ein Log gekürzt oder ersetzt, erscheint ab dann die neue Datei.
