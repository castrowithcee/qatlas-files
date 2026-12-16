---
title: Committen
keywords: [Git, Commit, ändern, Nachricht, Hook, Signatur, abgelehnt]
---
# Committen

- {project.commit} öffnet die Nachricht in diesem Tab, mit Repository und Branch im Titel. Es geht, sobald etwas vorgemerkt ist und kein Konflikt bleibt. {save} committet mit der Nachricht, `Jetzt committen`. {back} hebt die Nachricht für später auf.
- {project.amend} öffnet den letzten Commit mit seiner Nachricht zum Ändern, zusammen mit dem, was jetzt vorgemerkt ist. Hat das Remote den Commit schon, warnt eine Frage, dass dein Branch und das Remote auseinanderlaufen: {confirm} macht weiter, {back} bricht ab.
- Hooks und Signaturen laufen wie in einer Shell, und ihre Ausgabe ist zu sehen. Ihre Fragen kann hier niemand beantworten.

# Nach einem Commit

- Haben Hooks etwas gesagt, listet ein Hinweis es auf. {back} schließt ihn.
- Hat Git den Commit abgelehnt, bleibt die Nachricht, und eine Frage nennt den Grund. `Shell öffnen` öffnet eine Shell im Repository, wo Git und seine Hooks fragen können, was sie brauchen. `Zurück` schließt die Frage und behält die Nachricht.
