---
title: Git-Konten
keywords: [Git-Konto, Token, GitHub, GitLab, Gitea, Forgejo, Codeberg, API, Scope, Zertifikat]
---
# Wozu sie da sind

Mit einem Konto fragt qfiles einen Git-Host wie GitHub nach deinen Repos. Der Host erkennt dich an einem Token, das du auf seinen Webseiten erstellst. Das Token liegt allein im Tresor dieses Geräts. Es geht an die Adresse seines Kontos und nirgendwo sonst hin, nie auf einen Server, auf dem du arbeitest.

# Ein Konto anlegen

Der Befehl `add git account` beginnt damit. Gibt es keinen Tresor, bietet qfiles zuerst an, einen anzulegen: {confirm} macht weiter, {back} bricht ab. Ein gesperrter Tresor fragt nach seiner Passphrase.

- `Git-Host` ist die Art: GitHub, GitLab, Codeberg, Forgejo oder Gitea. Für GitHub, GitLab.com und Codeberg ist die Adresse ausgefüllt. Für einen eigenen Server gibst du seine Adresse ein, mit Ordner, falls er einen hat.
- Die Adresse braucht `https`. `http` geht nur für dieses Gerät selbst.
- Den Namen wählst du frei, jeden einmal.
- Danach fragt qfiles verdeckt nach dem Token. Es fragt den Git-Host, wem das Token gehört, und {back} bricht das ab. Nimmt der Host ein Token nicht an, fragt es erneut. Liegt es an der Adresse oder am Zertifikat, kommt das Formular zurück.

# Kleinste Rechte

qfiles liest nur. Erstelle ein Token, das nicht mehr darf:

- **GitHub:** ein fine-grained Token für deine Repos mit der Berechtigung `Metadata: read`. Ein klassisches Token kann private Repos nicht lesen, ohne auch schreiben zu dürfen.
- **GitLab:** der Scope `read_api`.
- **Codeberg, Forgejo und Gitea:** `read:user` und `read:repository`.

Sagt der Git-Host, dass ein Token mehr darf, nennt qfiles diese Rechte und fragt, ob es das Token speichern soll: {confirm} speichert es, {back} verwirft es. Nicht jeder Host sagt das: GitHub schweigt zu fine-grained Tokens, und bei Forgejo und älteren Versionen von Gitea zeigt sich nur, dass ein Token Benachrichtigungen lesen darf.

# Konten pflegen

- `check git account` fragt den Git-Host, ob das Token noch funktioniert und wem es gehört.
- `renew git token` ersetzt das alte Token durch ein anderes, zum Beispiel nach seinem Ablauf.
- `remove git account` entfernt das Konto und sein Token nach einer Rückfrage von diesem Gerät: {confirm} entfernt beide, {back} behält sie. Widerrufe das Token auch beim Git-Host.

Jeder dieser Befehle zeigt deine Konten als Liste. Tippen filtert sie, {enter} nimmt das markierte, und {back} schließt die Liste. Der Bereich Tresor zeigt die Tokens neben deinen SSH-Schlüsseln, nie ihren Inhalt.

# Wenn es nicht funktioniert

- **Dem Zertifikat wird nicht vertraut:** Ein eigener Server kann ein Zertifikat haben, das dieses Gerät nicht kennt. Nimm seine Zertifizierungsstelle in die Zertifikate des Systems auf.
- **Unter der Adresse gibt es keinen solchen Git-Host:** Die Adresse oder die Art des Git-Hosts ist falsch, oder der Server verweist auf eine andere Adresse. qfiles folgt ihr mit einem Token nie.
