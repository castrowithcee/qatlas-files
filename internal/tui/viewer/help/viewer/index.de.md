---
title: Dateien
keywords: [Ansicht, Text, Bytes, Hex, Log, Mitlaufen, Suche, groß]
---
# In einer Datei bewegen

- Die Pfeiltasten, {page.up} und {page.down} blättern. {first} und {last} gehen an den Anfang und das Ende.
- {viewer.go} fragt in einem Formular nach einem Ort: einem Anteil wie `50%`, einem Byte wie `4096` oder einer Adresse wie `0x1000`. {save} geht dorthin, und ein Ort hinter dem Ende ist das letzte Byte. Ein Text, der kein Ort ist, wird unter dem Feld abgelehnt. {back} schließt das Formular.
- qfiles liest nur den Teil auf dem Bildschirm und etwas darum herum. Eine Datei jeder Größe öffnet sofort.

# Text und Bytes

- {edit} öffnet die Datei im Editor. Was der Editor nicht nehmen kann, erscheint hier.
- Text erscheint in den Farben seiner Sprache. Was kein Text ist, erscheint als Bytes mit ihrer Adresse. {viewer.hex} wechselt zwischen beidem.
- {viewer.wrap} bricht lange Zeilen um und {viewer.numbers} zeigt Zeilennummern. In einer großen Datei erscheinen sie nur so weit, wie du vom Anfang aus geblättert hast.
- Steuerzeichen erreichen nie dein Terminal. Sie erscheinen als Text, etwa `\x1b`.
- {info} zeigt Größe, Zeit, Rechte und Besitzer.

# Bilder

- PNG-, JPEG-, GIF- und WebP-Dateien erscheinen als Bild, erkannt am Inhalt und nicht am Namen. Von einem bewegten GIF erscheint das erste Bild, und ein JPEG wird so gedreht, wie die Kamera es vermerkt hat.
- Ein Bild braucht ein Terminal, das Bilder zeichnet, etwa mit Bildern nach Kitty, iTerm2 oder Sixel, und in den Einstellungen eingeschaltete Bilder. Ohne beides stehen Format und Größe in Pixeln über den Bytes.
- {viewer.hex} wechselt zwischen Bild und Bytes. Ein Bild, das lädt, bricht {back} ab.
- Die Vorschau neben einer Liste zeigt das Bild ebenfalls. Auf einem anderen Host lädt sie von selbst nur kleine Bilder. Ein größeres siehst du, wenn du die Datei öffnest.
- Ein Bild über 40 Millionen Pixel oder 32 MiB wird nicht gezeigt.

# Suchen

- {search} fragt in einem Formular nach dem Text, das die letzte Suche enthält. {save} sucht vom oberen Bildschirmrand an in der ganzen Datei, und ein leerer Text beendet die Suche. Groß- und Kleinschreibung sind gleich.
- Ein Treffer ist im Text markiert, und die Ansicht springt dorthin. Gibt es keinen, sagt eine Meldung es.
- {viewer.next} und {viewer.prev} gehen zum nächsten und vorigen Treffer. {back} bricht eine Suche ab, die zu lange dauert.

# Logs

- {viewer.follow} geht ans Ende und zeigt, was dazukommt. Blätterst du hoch, bleibt der Bildschirm dort, bis du ans Ende zurückgehst.
- Wird ein Log gekürzt oder ersetzt, erscheint ab dann die neue Datei.
