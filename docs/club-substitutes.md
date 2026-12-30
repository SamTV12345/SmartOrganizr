# Aushilfen anfragen (Verein → Termine → Aushilfen)

Die Leitung fragt für einen Termin externe Musiker an, die keinen Account haben.
Ergebnis ist ein persönlicher Link. Verschickt wird er nur, wenn die Leitung
„Per E-Mail senden“ klickt. Die Aushilfe sagt unter `/ui/substitute/:token` ohne
Login zu oder ab und bekommt nach der Zusage die freigegebenen Stimmen als PDF.

## Datenmodell (`00040_club_substitutes.sql`)

- `club_substitute_request`: Name, Register/Instrument, E-Mail, Nachricht,
  `token_hash` (SHA-256), Status `OPEN`/`YES`/`NO`/`REVOKED`, Kommentar.
- `club_substitute_part`: für diese Anfrage freigegebene `club_score_part`.

Beides hängt per Cascade am Termin. „Löschen“ entfernt die Anfrage samt Daten.

## API

Leitung (Admin/CoAdmin), unter `/api/v1/clubs/{clubId}/events/{eventId}/substitutes`:

| Route | Zweck |
| --- | --- |
| `GET` / `POST` | Übersicht / anlegen (Antwort enthält den Link) |
| `POST /{id}/link` | neuer Link, der alte ist sofort ungültig |
| `POST /{id}/mail` | aktuellen Link mailen; der Client schickt das Token mit |
| `POST /{id}/revoke` | endgültig zurückziehen |
| `DELETE /{id}` | löschen |

Öffentlich, nur mit Token, unter `/api/public/substitutes/{token}`:
`GET`, `PUT /response`, `GET /parts/{partId}/pdf`.

## Sicherheit

- Token: 256 Bit Zufall. Der Server kennt nur den Hash und kann den Link später
  nicht wieder anzeigen.
- Unbekannt, ersetzt, zurückgezogen und abgelaufen antworten gleich (404).
- Der Link gilt bis zum Terminende, ohne Endzeit bis 24 Stunden nach Beginn.
- Antworten gehen bis zum Beginn, nicht bei abgesagten Terminen (409).
- PDF vor der Zusage: 403. Nicht freigegebene Stimme: 404.
- `Referrer-Policy: no-referrer`, `Cache-Control: no-store`, `noindex`; PDF als
  Download mit `nosniff`.
- Die Seite startet kein Keycloak, damit das Token in keiner Weiterleitung landet.

## Grenzen

- Aushilfen zählen nicht in Zusagen, Anwesenheit oder Statistik der Mitglieder.
- Freigegebene Stimmen lassen sich nach dem Anlegen nicht ändern.
- Keine Benachrichtigung an die Leitung bei einer Antwort.
- Der Link steht im URL-Pfad und damit in Zugriffslogs eines Reverse-Proxys.
