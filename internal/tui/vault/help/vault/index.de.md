---
title: Tresor
keywords: [Tresor, Passphrase, Wiederherstellungsschlüssel, verschlüsselt, sperren, löschen]
---
# Wofür er da ist

Der Tresor bewahrt SSH-Schlüssel, Tokens für Git-Hosts und ungespeicherte Änderungen an geschützten Dateien verschlüsselt auf diesem Gerät auf. Er ist freiwillig: Ohne ihn funktioniert qfiles und fragt nie danach. Er enthält nie Passwörter und wird nie auf einen Host kopiert.

# Öffnen und sperren

- {new} im Bereich Tresor legt ihn an.
- qfiles fragt erst nach der Passphrase, wenn etwas den Tresor braucht. {lock} öffnet oder sperrt ihn jederzeit.
- Der Tresor sperrt von selbst nach einigen Minuten ohne Nutzung, einstellbar in den Einstellungen, und wenn qfiles endet.
- Solange er gesperrt ist, warten neue Einträge verschlüsselt und kommen beim Öffnen dazu.
- Die Seite ist leer und sagt es, bis es einen Tresor gibt. Ein gesperrter Tresor zeigt keine Einträge, ein offener listet seine Schlüssel, Tokens und ungespeicherten Änderungen.
- `Passphrase oder Wiederherstellungsschlüssel` wird verdeckt abgefragt. {enter} öffnet den Tresor, und nach einer falschen fragt es erneut. Braucht etwas anderes den Tresor, kommt dieselbe Frage von selbst, und {back} lehnt ab.

# Passphrase und Wiederherstellungsschlüssel

Jedes von beiden öffnet den Tresor, sonst nichts, auch nicht sudo oder Administratorrechte. Verlierst du beide, ist der Inhalt verloren.

- qfiles zeigt den Wiederherstellungsschlüssel einmal. Bewahre ihn nicht auf diesem Gerät auf.
- {vault.passphrase} setzt eine neue Passphrase mit der alten oder mit dem Wiederherstellungsschlüssel.

# Die Fragen

- Eine neue Passphrase wird zweimal abgefragt. Ist sie leer oder stimmen beide Eingaben nicht überein, fragt qfiles erneut. Der neue Tresor zeigt danach seinen Wiederherstellungsschlüssel.
- Um die Passphrase zu ändern, fragt qfiles zweimal nach der neuen und dann nach der bisherigen Passphrase oder dem Wiederherstellungsschlüssel. Nach einer falschen fragt es erneut.
- Der Wiederherstellungsschlüssel erscheint in einem Hinweis, in Gruppen zum Aufschreiben. {back} schließt ihn, und er erscheint nie wieder.
- {vault.recovery} fragt zuerst, ob ein neuer Wiederherstellungsschlüssel erzeugt werden soll: {confirm} tut es, und der alte funktioniert nicht mehr, {back} lässt ihn.
- {delete} auf einem Eintrag fragt, ob er aus dem Tresor gelöscht werden soll: {confirm} löscht ihn, das lässt sich nicht zurücknehmen, {back} behält ihn.
