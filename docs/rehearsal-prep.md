# Probenvorbereitung

Zu einem Vereinstermin hinterlegt die Leitung Hinweise zum Üben (Stück, Takte,
Text, optional für ein Register). Mitglieder sehen sie am Termin, haken sie für
sich ab und öffnen von dort ihre Noten. Zu finden unter *Verein → Termine*
(mit Bearbeitung) und *Meine Termine → Vereinstermine* (nur lesen und abhaken).

## Datenmodell (Migration 00038)

- `club_rehearsal_hint`: hängt am **Termin**, nicht an Programmzeilen, weil das
  Programm beim Speichern komplett neu angelegt wird. `score_id` und
  `section_fk` werden beim Löschen von Werk bzw. Register auf NULL gesetzt; der
  Titel steht zusätzlich im Hinweis. Ohne Register gilt der Hinweis für alle.
- `club_rehearsal_hint_practiced`: privates Häkchen je Hinweis und Nutzer.

## API

Unter `/v1/clubs/{clubId}/events/{eventId}/rehearsal-hints`:

| Methode | Pfad | Recht |
| --- | --- | --- |
| GET | – | Mitglied, das den Termin sehen darf |
| POST | – | Leiter/Co-Leiter |
| PUT | `/order` (alle IDs in neuer Reihenfolge) | Leiter/Co-Leiter |
| PUT, DELETE | `/{hintId}` | Leiter/Co-Leiter |
| PUT | `/{hintId}/practiced` | Mitglied, nur für sich |

Registergebundene Termine sind für andere Register nicht vorhanden (404).
Werk und Register müssen zum Verein gehören. Takte: 1–9999, „bis“ nur mit
„von“ und nicht kleiner.

## Noten öffnen

Der Server liefert je Hinweis, was für das Mitglied abspielbar ist:

1. `playStart`: Das Stück steht im Programm und es gibt etwas zu zeigen. Der
   Spielmodus öffnet mit `/play/event/{clubId}/{eventId}?start={playStart}`.
   Gesucht wird erst nach dem Archivwerk, dann nach gleichem Titel.
2. `partId`: sonst die eigene Stimme aus dem Notenarchiv, als PDF in neuem Tab.
3. Beides leer: kein Knopf.

## Grenzen

- Es gibt keine Auswertung der Häkchen für die Leitung, auch nicht als Summe.
- Häkchen bleiben beim Bearbeiten eines Hinweises erhalten.
- Bei Terminserien gelten Hinweise nur für den einzelnen Termin.
- Ob ein Termin Hinweise hat, zeigt sich erst beim Aufklappen.
