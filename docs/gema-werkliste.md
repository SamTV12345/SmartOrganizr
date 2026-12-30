# Werkliste für die GEMA-Meldung

Im Programm eines Termins öffnet die Leitung über „Werkliste für GEMA" eine
Vorschau mit Titel, Komponist, Bearbeiter und Dauer. Lücken sind markiert und
lassen sich für diesen Export ergänzen. Export als CSV oder über den
Browserdruck.

Es ist eine Hilfe zum Abtippen, **kein offizielles GEMA-Format** und nicht
automatisch einreichbar.

## Datenmodell

Keine eigenen Tabellen. Grundlage ist das gespeicherte Programm
(`club_event_program`) mit verknüpftem Archivstück (`club_score`) oder
verknüpfter Note (`elements` + `authors`).

- **Vorrang:** Nennt das Archivstück Komponist oder Bearbeiter, gilt nur das
  Archivstück, sonst nur die Note. Beide werden nie gemischt, denn es können
  verschiedene Bearbeitungen sein.
- Noten zählen nur, solange ihr Besitzer Mitglied des Vereins ist.
- Fehlendes bleibt `null` und steht in `missing`. Dauer 0 gilt als fehlend.

## API

`GET /v1/clubs/{clubId}/events/{eventId}/program/gema`

Rechte wie Programm bearbeiten (Leiter, Co-Leiter), sonst 403. Gehört der
Termin zu einem anderen Verein: 404.

## CSV

Semikolon, UTF-8 mit BOM, CRLF. Texte, die mit `= + - @`, Tab oder
Zeilenumbruch beginnen, bekommen ein `'` vorangestellt, damit Excel sie nicht
als Formel ausführt (`ui/src/utils/GemaExport.ts`).

## Grenzen

- Ergänzungen im Dialog werden nicht gespeichert.
- Ob ein Stück keinen Bearbeiter hat oder er nur nicht hinterlegt ist, weiß das
  System nicht; beides wird als fehlend markiert.
- Ansagen oder Pausen im Programm erscheinen ebenfalls in der Liste.
- Die GEMA verlangt bürgerliche Vor- und Nachnamen, bei Ernster Musik auch
  Spieldauer, Zahl der Ausübenden und, falls vorhanden, Verlag und Werknummer
  ([gema.de, Musikvereine](https://www.gema.de/de/musiknutzer/branchen/musikvereine)).
  Ausübende, Verlag und Werknummer kennt SmartOrganizr nicht.
