# Besetzungscheck

Zeigt der Vereinsleitung vor einem Termin, in welchen Registern jemand fehlt.

## Was

- Pro Register gibt es eine optionale **Mindestbesetzung** (Verein → Mitglieder →
  Register). Leer heißt: keine Prüfung.
- Im Reiter „Termine“ steht an jedem kommenden, nicht abgesagten Termin ein
  Hinweis wie „Tuba fehlt, Horn unsicher“. Aufgeklappt zeigt er Zahlen und Namen.
- Hat kein Register des Termins eine Mindestbesetzung, erscheint nichts.

## Regeln

| Status | Bedeutung |
| --- | --- |
| `OK` | Zusagen ≥ Minimum |
| `UNSURE` | Zusagen < Minimum, mit Vielleicht und Offenen aber erreichbar |
| `MISSING` | auch mit Vielleicht und Offenen nicht erreichbar |

- Jedes Mitglied zählt genau einmal, und zwar in seinem Register.
- Eine ausdrückliche Rückmeldung (auch „Vielleicht“) geht vor. Ohne Rückmeldung
  zählt eine Abwesenheit wie eine Absage. So rechnet auch „erwartet“.
- Abwesenheiten gelten für ganze Kalendertage, erster und letzter Tag inklusive.
- Registertermine prüfen nur das eigene Register.
- Mitglieder ohne Register zählen nicht mit; ihre Anzahl steht als Hinweis dabei.

Die Logik liegt ohne Datenbankzugriff in `api_go/schedule/domain/lineup.go`.

## Datenmodell

`club_section.min_lineup INT NULL` (Migration `00039_section_min_lineup.sql`).

## API

Alles nur für Leiter und Co-Leiter.

| Methode | Pfad | Zweck |
| --- | --- | --- |
| `PUT` | `/v1/clubs/{clubId}/sections/{sectionId}/min-lineup` | `{minLineup}`: 1–999, `null` = aus |
| `GET` | `/v1/clubs/{clubId}/lineup` | alle kommenden Termine, nur Zahlen |
| `GET` | `/v1/clubs/{clubId}/events/{eventId}/lineup` | ein Termin mit Namen |

Die Anzahl der Queries für die Terminliste hängt nicht von der Zahl der Termine ab.
`GET …/sections` liefert `minLineup` mit und ist für alle Mitglieder lesbar.

## Rechte

Namen richten sich nach `feedback_visibility`, genau wie bei den Rückmeldungen.
Bei „nur Berechtigte“ sieht auch ein Leiter ohne diese Berechtigung nur die Zahlen
und den eigenen Namen. Registerführer und Mitglieder bekommen den Check nicht.

## Grenzen

- Keine Benachrichtigungen und keine Aushilfen.
- Der Kalendertag eines Termins wird in UTC bestimmt, wie bei den Erinnerungen.
- Das Dashboard zeigt den Hinweis nicht.
