---
title: Systemordner
keywords: [System, Warnung, etc, Betriebssystem, Schutz]
---
# Die Warnung

qfiles warnt, bevor es etwas in einem Ordner ändert, der zum Betriebssystem gehört, etwa `/etc`. Das gilt für Dateien, die du speicherst, anlegst, löschst, verschiebst oder mit anderen Rechten versiehst, auch wenn ein Link dorthin führt.

Die Frage nennt den Ordner, den Host und den Pfad, um den es geht, und sagt, dass ein Fehler dort verhindern kann, dass der Host startet oder funktioniert.

- {confirm} macht mit dieser Änderung weiter. Die nächste Änderung im Ordner fragt erneut.
- {system.always} macht weiter und warnt für diesen Systemordner nicht mehr, bis qfiles endet.
- {back} stoppt die Änderung und lässt alles, wie es ist.
