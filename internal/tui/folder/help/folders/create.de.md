---
title: Anlegen, kopieren und verschieben
keywords: [neu, Datei, Ordner, Link, umbenennen, kopieren, ausschneiden, einfügen, verschieben, duplizieren, Konflikt, ersetzen, zusammenführen, Archiv, packen, entpacken, zip, tar]
---
# Anlegen und umbenennen

- {new} legt eine Datei an, {folder.new.folder} einen Ordner und {folder.new.link} einen symbolischen Link. Ein Name wie `a/b` legt auch den Ordner `a` an.
- Vorhandenes wird nie ersetzt.

# Die Formulare

- {new}, {folder.new.folder} und {folder.new.link} fragen in einem Formular nach einem Namen. Der Knopf `Anlegen` oder {save} legt ihn in diesem Ordner an. Ist ein Name reserviert, zu lang, hat er ein `/` an falscher Stelle oder ist vergeben, sagt das Formular es unter dem Feld.
- Ein Link fragt auch nach seinem Ziel, relativ zum Ordner des Links oder ab `/`. Der markierte Eintrag wird vorgeschlagen.
- {rename} fragt nach dem neuen Namen. Der erste getippte Text ersetzt den Namen bis zur Endung, und derselbe Name ändert nichts. Sind mehrere Einträge ausgewählt, öffnet sich eine Liste ihrer Namen.

# Kopieren und verschieben

- {folder.copy.over} kopiert die ausgewählten Einträge in den anderen Ordner, {folder.move.over} verschiebt sie dorthin. Ohne Auswahl gilt der markierte Eintrag.
- {copy} merkt Einträge zum Kopieren und {folder.cut} zum Verschieben. {folder.paste} bringt sie dann in den Ordner, in dem du bist, auch in einem anderen Tab oder auf einem anderen Host.
- {clone} dupliziert die ausgewählten Einträge oder den markierten im selben Ordner. Die Kopie bekommt eine Nummer, etwa `notizen (2).txt`, und die Markierung.
- Ist ein Name belegt, fragt qfiles, siehe unten.
- Links bleiben Links. Rechte und Zeiten bleiben erhalten, der Besitzer nur, wo du ihn setzen darfst.
- Alles läuft im Hintergrund. Der Bereich Aufträge zeigt, wie weit es ist.

# Ein Archiv packen

- {folder.archive} packt die ausgewählten Einträge oder den markierten in ein Archiv in diesem Ordner. Das Formular fragt nach Name und Format: `.zip`, `.tar.gz` oder `.tar.zst`. Das Format vom letzten Mal ist schon gewählt, und ist der Name vergeben, sagt das Formular es.
- Links bleiben Links. Pipes, Sockets und Geräte bleiben draußen, und der Bereich Aufträge nennt sie.
- Das Archiv erscheint erst, wenn es vollständig ist. Lässt sich etwas nicht lesen, gibt es keines, und Aufträge nennt, was es war.
- Ein anderer Host nutzt sein eigenes `zip` oder `tar`. Fehlen sie oder reichen deine Rechte nicht, packt qfiles selbst, auch mit sudo. Der Inhalt geht dann über die Verbindung.
- {folder.undo} legt das Archiv in den Papierkorb.

# Ein Archiv entpacken

- {folder.extract} entpackt die ausgewählten Archive oder das markierte, jedes in einen neuen Ordner daneben mit seinem Namen. Ist der Name vergeben, bekommt der Ordner eine Nummer. Es geht mit `.zip`, `.tar`, `.tar.gz`, `.tgz`, `.tar.zst` und `.tzst`.
- Der Ordner erscheint erst, wenn alles darin ist. Ein beschädigtes Archiv oder eines mit Passwort hinterlässt keinen, und Aufträge nennt den Grund.
- Nichts landet außerhalb des neuen Ordners. Einträge, die woandershin wollen, bleiben draußen, ebenso Geräte, Pipes und Sockets, und Aufträge nennt sie. Keine Datei behält ihren alten Besitzer oder das Recht, als anderer Benutzer zu laufen.
- Ein anderer Host nutzt sein eigenes `unzip` oder `tar`. Fehlen sie, reichen deine Rechte nicht oder ist ein Archiv ungewöhnlich, entpackt qfiles selbst. Der Inhalt geht dann über die Verbindung.
- {folder.undo} legt den Ordner in den Papierkorb.

# Wenn ein Name vergeben ist

Kopieren, Verschieben und Zurückholen halten bei einem Namen an, den es schon gibt, und fragen. Die Frage zeigt den Ordner mit Zeit und Größe des alten und des neuen Eintrags.

- `Auslassen` lässt diesen Eintrag weg und macht mit dem Rest weiter.
- `Umbenennen` legt den neuen Eintrag unter einem anderen Namen neben den alten.
- `Ersetzen` gibt es nur für eine Datei über einer Datei. Der alte Inhalt wird endgültig gelöscht.
- `Zusammenführen` gibt es nur für einen Ordner über einem Ordner. Es behält, was da ist, und fügt den Rest hinzu. Beim Zurückholen aus dem Papierkorb wird nie zusammengeführt.
- Ein Ordner und eine Datei können einander nicht ersetzen, darum gibt es nur `Auslassen` und `Umbenennen`.
- Zuerst {forall} und dann eine Antwort lässt sie für jeden weiteren vergebenen Namen dieses Auftrags gelten. {back} bricht den Auftrag ab.
