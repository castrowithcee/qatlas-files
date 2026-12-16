---
title: Andere Hosts
keywords: [ssh, Host, Verbindung, Passwort, Schlüssel]
---
# Hosts

Dieser Bereich zeigt die Hosts deiner SSH-Konfiguration, auch die aus eingebundenen Dateien. {enter} öffnet den markierten in einem neuen Tab, {new} fragt nach jedem anderen, etwa `user@host:port`: Tippe ihn, {enter} öffnet ihn in einem neuen Tab, und {back} schließt die Frage. Ein Name, der kein Host ist, wird abgelehnt. Beim Start öffnet `qfiles host:pfad` einen Ort auf einem Host.

qfiles verbindet sich mit dem `ssh` dieses Geräts. Konfiguration, Zwischenhosts, Schlüssel und Agent gelten deshalb wie gewohnt. Alle Tabs eines Hosts teilen sich eine Verbindung.

# Rückfragen

- Was `ssh` fragt, erscheint als Dialog, und der Dialog nennt den Host, um den es geht. Passwörter gehen nur an `ssh` und werden nicht gespeichert.
- Ein neuer Hostschlüssel fragt, ob du ihm vertraust. {confirm} lässt `ssh` den Schlüssel merken und verbinden, {back} lehnt ab, und es verbindet nichts.
- Ein Ja oder Nein von `ssh`, etwa ob ein Schlüssel benutzt werden darf, nimmt {confirm} für Ja und {back} für Nein.
- Ein Passwort oder eine Passphrase tippst du verdeckt. {enter} gibt sie an `ssh`, {back} gibt die Anmeldung auf. Nach einer falschen fragt der Dialog erneut.
- Ein Hinweis sagt, worauf `ssh` wartet, etwa auf eine Berührung deines Sicherheitsschlüssels. {back} schließt ihn.
- Eine Frage, die während einer Eingabe kommt, wartet in der Kopfzeile, bis du {answer} drückst.
- Vergleiche bei einem neuen Host den Fingerprint, bevor du ihm vertraust. Mit einem Host, dessen Schlüssel sich geändert hat, verbindet sich qfiles nie.

# Abgebrochene Verbindungen

Die Kopfzeile meldet, wenn die Verbindung zum Host eines Tabs getrennt ist, und ein Klick darauf öffnet diesen Bereich. Die Tabs bleiben offen, und {reload} verbindet erneut, ebenso die nächste Aktion dort.
