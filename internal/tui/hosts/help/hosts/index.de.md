---
title: Andere Hosts
keywords: [ssh, Host, Verbindung, Passwort, Schlüssel]
---
# Hosts

Dieser Bereich zeigt die Hosts deiner SSH-Konfiguration, auch die aus eingebundenen Dateien. {enter} öffnet den markierten in einem neuen Tab, {new} jeden anderen, etwa `user@host:port`. Beim Start öffnet `qfiles host:pfad` einen Ort auf einem Host.

qfiles verbindet sich mit dem `ssh` dieses Geräts. Konfiguration, Zwischenhosts, Schlüssel und Agent gelten deshalb wie gewohnt. Alle Tabs eines Hosts teilen sich eine Verbindung.

# Rückfragen

- Was `ssh` fragt, erscheint als Dialog. Passwörter gehen nur an `ssh` und werden nicht gespeichert.
- Eine Frage, die während einer Eingabe kommt, wartet in der Kopfzeile, bis du {answer} drückst.
- Vergleiche bei einem neuen Host den Fingerprint, bevor du ihm vertraust. Mit einem Host, dessen Schlüssel sich geändert hat, verbindet sich qfiles nie.

# Abgebrochene Verbindungen

Die Kopfzeile meldet, wenn die Verbindung zum Host eines Tabs getrennt ist, und ein Klick darauf öffnet diesen Bereich. Die Tabs bleiben offen, und {reload} verbindet erneut, ebenso die nächste Aktion dort.
