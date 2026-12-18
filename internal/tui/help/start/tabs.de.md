---
title: Tabs
keywords: [Tabs, anheften, lösen, Start, schließen, ungespeichert, verwerfen, beenden, Aufträge, Liste]
---
# Tabs

Der Bereich Dateien hat Tabs für Ordner, Dateien, Projekte, Suchen und Ausgaben. Jeder Tab zeigt einen Ort auf einem Host. Seine erste Zeile nennt Host und Pfad, rechts steht der Branch eines Git-Repositorys, wo ein Klick das Projekt öffnet. Eine Markierung am Tab steht für ungespeicherte Änderungen.

- {tab.new} öffnet den markierten Eintrag, oder den aktuellen Ort noch einmal, in einem neuen Tab.
- {tab.prev} und {tab.next} wechseln die Tabs, {tab.move.left} und {tab.move.right} verschieben den Tab.
- {tab.close} schließt den Tab.

# Alle Tabs

{tab.list} listet alle offenen Tabs mit ihrem Ort.

- Tippe, um die Liste nach Titeln zu filtern. {enter} wechselt zum markierten Tab.
- {tab.close}, {tab.move.left} und {tab.move.right} wirken auf den markierten Tab.
- {back} schließt die Liste und bleibt, wo du warst.

# Änderungen verwerfen

Eine Frage erscheint, wenn das Schließen eines Tabs oder das Verlassen der Einstellungen ungespeicherte Änderungen verlieren würde.

- {confirm} verwirft sie und führt aus, worum du gebeten hast.
- {back} lässt alles, wie es ist. Der Tab bleibt offen.

# Beenden

{quit} beendet qfiles sofort, wenn nichts auf dem Spiel steht. Sonst nennt eine Frage jeden Tab mit ungespeicherten Änderungen und jeden Auftrag, der noch läuft.

- {confirm} verwirft die Änderungen oder bricht die Aufträge ab und beendet qfiles. Was ein Auftrag bis dahin fertig hat, bleibt, den Rest erledigt er nicht.
- {back} beendet nichts und lässt alles weiterlaufen.

# Angeheftete Tabs

Ein angehefteter Tab öffnet sich bei jedem Start von qfiles, in jedem Fenster. Er steht links von den anderen Tabs und beginnt mit `■` (`#` in einem einfachen Terminal). Alle anderen Tabs gelten bis zum Beenden.

- Suche nach `pin tab` unter {command}, um den aktiven Tab anzuheften, und noch einmal, um ihn zu lösen. Das geht mit Ordnern, Dateien in Ansicht oder Editor, Projekten und ihrem Verlauf.
- {tab.move.left} und {tab.move.right} ändern die Reihenfolge der angehefteten Tabs dauerhaft.
- Einen angehefteten Tab zu schließen oder darin woandershin zu gehen, gilt nur für dieses Fenster. Der nächste Start öffnet wieder den angehefteten Ort.
- Beim Start steht der aktuelle Ordner, oder der genannte Ort, hinter den angehefteten Tabs. Ist dieser Ort angeheftet, öffnet sich stattdessen sein Tab.
- Ein angehefteter Tab liest seinen Ort erst, wenn du zu ihm wechselst. Bis dahin verbindet sich qfiles nicht mit seinem Host.
- Andere Fenster übernehmen eine Änderung beim nächsten Start. Die Liste steht in `~/.qatlas/files/tabs.yaml` und lässt sich bearbeiten.
