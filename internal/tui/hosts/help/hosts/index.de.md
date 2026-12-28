---
title: Andere Hosts
keywords: [ssh, Host, Verbindung, Passwort, Schlüssel, installieren, aktualisieren, starten, entfernen]
---
# Hosts

Dieser Bereich zeigt die Hosts deiner SSH-Konfiguration, auch die aus eingebundenen Dateien. {enter} öffnet den markierten in einem neuen Tab, {new} fragt nach jedem anderen, etwa `user@host:port`: Tippe ihn, {enter} öffnet ihn in einem neuen Tab, und {back} schließt die Frage. Ein Name, der kein Host ist, wird abgelehnt. Beim Start öffnet `qfiles host:pfad` einen Ort auf einem Host.

qfiles verbindet sich mit dem `ssh` dieses Geräts. Konfiguration, Zwischenhosts, Schlüssel und Agent gelten deshalb wie gewohnt. Alle Tabs eines Hosts teilen sich eine Verbindung.

Unter Windows kann `ssh` keine Verbindung teilen. Dort meldet sich qfiles mehrmals an und hält diese Anmeldungen offen. Mit einem Passwort fragt der Host deshalb öfter, mit einem Schlüssel nicht: Nimm einen im Tresor oder im `ssh-agent` von Windows. Mit einem Passwort zeigen Ordner die Namen der Besitzer und den Stand von Git erst nach einem Befehl, den du dort ausgeführt hast. Fehlt `ssh`, installiere das optionale Feature OpenSSH-Client in den Einstellungen von Windows unter Optionale Features.

# qfiles auf einem Host

Auf einem Host, an dem du dich oft anmeldest, kannst du qfiles selbst installieren. Bei verbundenen Hosts zeigt die Liste die Version dort und ob eine neuere da ist.

- {hosts.install} installiert das neueste Release auf dem markierten Host oder aktualisiert es. Vorher nennt ein Dialog Host, Ort und beide Versionen: {confirm} stimmt zu, {back} lässt den Host, wie er ist. Dieses Gerät lädt und prüft das Release, der Host braucht also kein Internet.
- Eine neue Installation liegt in `~/.local/bin`, eine vorhandene wird dort aktualisiert, wo sie liegt. In einem Ordner des Systems fragt qfiles danach und nach `sudo` wie gewohnt. Scheitert etwas, bleibt die vorige Version. Die Übertragung ist ein Auftrag und lässt sich im Bereich Aufträge abbrechen.
- Findet die Shell dort qfiles nicht, zeigt ein Hinweis die Zeile für ihre Startdatei, und {back} schließt ihn. qfiles ändert keine solche Datei.
- {hosts.start} startet qfiles auf dem Host in diesem Terminal. Wenn du es beendest, bist du wieder hier.
- `remove qfiles` in der Befehlssuche ({command}) entfernt nach einer Rückfrage Programm, Kurzbefehle und Manpage: {confirm} entfernt sie, {back} behält sie. Einstellungen und Daten in `~/.qatlas/files/` bleiben.
- Ein anderes Programm mit dem Namen `qfiles` und eines aus einem Paket des Hosts bleiben unberührt. Ein Entwicklungsbuild von qfiles hat kein Release zum Installieren.

# Rückfragen

- Was `ssh` fragt, erscheint als Dialog, und der Dialog nennt den Host, um den es geht. Passwörter gehen nur an `ssh` und werden nicht gespeichert.
- Ein neuer Hostschlüssel fragt, ob du ihm vertraust. {confirm} lässt `ssh` den Schlüssel merken und verbinden, {back} lehnt ab, und es verbindet nichts.
- Ein Ja oder Nein von `ssh`, etwa ob ein Schlüssel benutzt werden darf, nimmt {confirm} für Ja und {back} für Nein.
- Ein Passwort oder eine Passphrase tippst du verdeckt. {enter} gibt sie an `ssh`, {back} gibt die Anmeldung auf. Nach einer falschen fragt der Dialog erneut.
- Ein Hinweis sagt, worauf `ssh` wartet, etwa auf eine Berührung deines Sicherheitsschlüssels. {back} schließt ihn.
- Unter Windows melden sich eine Shell und ein qfiles auf einem Host selbst an. `ssh` fragt dann direkt im Terminal.
- Eine Frage, die während einer Eingabe kommt, wartet in der Kopfzeile, bis du {answer} drückst.
- Vergleiche bei einem neuen Host den Fingerprint, bevor du ihm vertraust. Mit einem Host, dessen Schlüssel sich geändert hat, verbindet sich qfiles nie.

# Abgebrochene Verbindungen

Die Kopfzeile meldet, wenn die Verbindung zum Host eines Tabs getrennt ist, und ein Klick darauf öffnet diesen Bereich. Die Tabs bleiben offen, und {reload} verbindet erneut, ebenso die nächste Aktion dort.
