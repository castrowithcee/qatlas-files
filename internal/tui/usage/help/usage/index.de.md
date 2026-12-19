---
title: Speicherbelegung
keywords: [du, ncdu, Größe, Speicherplatz, belegt, Platte voll, Ordnergröße, größte, sudo, Administrator, Hardlink]
---
# Was den Platz belegt

- {usage.open} im Ordner zählt den markierten Ordner mit allem darunter, oder den gezeigten, wenn eine Datei markiert ist. Das Größte steht oben, jeweils mit seinem Anteil am Ordner.
- Die erste Zeile nennt die Summe dieses Ordners und was auf seinem Dateisystem frei ist.
- {enter} oder ein zweiter Klick geht in einen Ordner hinein, {usage.parent} wieder hinaus. Dafür wird nichts neu gezählt. {enter} auf einer Datei zeigt sie in ihrem Ordner, in einem neuen Tab.
- {reload} zählt noch einmal. {back} bricht ab, was zu lange dauert. Was bis dahin gefunden ist, bleibt.
- {search} filtert die Liste nach Namen.

# Was die Summen bedeuten

- qfiles zählt den belegten Platz, wie `du`. Eine Datei mit Löchern belegt weniger als ihre Größe, und eine Datei mit mehreren Namen (Hardlinks) zählt einmal.
- Andere Dateisysteme unterhalb des Ordners, etwa `/proc` oder eine eingehängte Platte, zählen nicht, und Links folgt qfiles nicht.
- Auf einem anderen Host zählt dessen `du`. Wo qfiles die Ordner über die Verbindung oder mit mehr Rechten als deinen lesen muss, erfährt es nur die Größe der Dateien, und der Tab sagt das.
- In sehr großen Ordnern stehen die kleinsten Einträge zusammen in einer Zeile als „kleinere Einträge“.

# Was sich nicht lesen lässt

- „nicht lesbar“ markiert einen Ordner ohne Zugriffsrecht. Eine Summe mit `≥` ist dann ein Mindestwert.
- {usage.sudo} zählt noch einmal und fragt nach sudo, unter Windows nach Administratorrechten, wo deine Rechte nicht reichen. Auf einem anderen Host dauert das länger.

# Löschen

- {toggle} wählt Einträge aus. {delete} legt sie oder den markierten in den Papierkorb und nimmt sie aus den Summen.
- Der Platz wird erst frei, wenn du den Papierkorb leerst, siehe den Bereich Papierkorb.
- Im Ordner macht {folder.undo} es rückgängig.
