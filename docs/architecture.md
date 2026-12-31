# Architektur des Backends

Das Backend ist ein Programm, innen aber in **Kontexte** geteilt (Domain-Driven Design), und jeder Kontext
hat **Schichten**, die nur nach innen zeigen (hexagonal). Vorbild ist PodFetch.

| Kontext | Inhalt | Adapter außer der Datenbank |
|---|---|---|
| `sheets` | gelesene Noten, Seiten, Anmerkungen, Tempo, Texterkennung | `pdf`, `recognition` |
| `library` | Ordner, Stücke, Personen, Konzerte, Inventur | `wikidata` |
| `archive` | Notenarchiv des Vereins, Stimmen | |
| `clubs` | Vereine, Mitglieder, Register, Einladungen, Dateien, Pinnwand, Umfragen, Instrumente | `mail` |
| `schedule` | Termine, Zusagen, Programm, Anwesenheit, Besetzung, Aushilfen, Dirigieren, Kalender | `ical`, `mail` |
| `messaging` | Chat, Benachrichtigungen auf Geräte und in offene Seiten | `webpush`, `live` |
| `identity` | Nutzer und ihre Konten | `keycloak` |
| `assistant` | Assistent, Titel und Komponist vom Foto lesen | `provider` |

## Ein Kontext von innen nach außen

Am Beispiel `api_go/sheets`, also allem, was auf dem Notenblatt steht:

| Schicht | Aufgabe | Darf kennen |
|---|---|---|
| `domain` | Begriffe und Regeln: gültige Seitenfolge, erlaubtes Tempo, wann Noten korrigiert werden dürfen. Dazu die Schnittstellen („Ports“) zu Speicher und Werkzeugen | nur `kernel`, `platform/fault`, Standardbibliothek |
| `services` | Anwendungsfälle: wer darf was, in welcher Reihenfolge | `domain` |
| `persistence` | Speicher in MySQL, eigene Abfragen in `persistence/queries`, daraus erzeugt `persistence/sqlc` | `domain`, Datenbank |
| `pdf`, `recognition` | weitere Adapter: pdfcpu und die neuronalen Netze aus `omr` | `domain`, ihr Werkzeug |

Darum herum:

- `controllers/<kontext>.go`: HTTP. Liest die Anfrage, ruft einen Anwendungsfall, schreibt die Antwort.
  Die Formen von Anfragen und Antworten stehen in `controllers/dto`.
- `routers`: welche Adresse zu welchem Handler gehört.
- `wiring`: setzt alles zusammen. Der einzige Ort, der alle Kontexte kennt. Was Tests ersetzen (Netze, Mail,
  Push), steht in `wiring.Outside`.
- `kernel`: nur die Typen der IDs, damit niemand eine Vereins-ID als Stück-ID übergibt.
- `platform/fault`: Fehler mit Art (`NotFound`, `Conflict`, …). `controllers/problem.go` macht daraus den
  HTTP-Status. Alles ohne Art ist ein interner Fehler: Er steht im Log, der Browser bekommt nur einen 500.
- `platform/mysqltx`: führt mehrere Änderungen in einer Transaktion aus. Dazu `sqlnull` (NULL-Werte), `mail`
  (Versand und Aussehen von Mails) und `database` (Verbindung, Migrationen).

## Regeln

1. Kontexte kennen sich nicht. Braucht einer etwas von einem anderen, beschreibt er es selbst als kleine
   Schnittstelle (`sheets/services/ports.go`), und `wiring` erfüllt sie.
2. Auf Dinge anderer Kontexte wird nur per ID verwiesen.
3. Jede Tabelle hat einen Besitzer. Andere fragen den Besitzer und nicht die Tabelle.
4. Was zusammen gelten muss, wird in einer Transaktion geändert, und zwar im Repository.
5. Regeln stehen in `domain`, nicht im Controller und nicht im SQL.

`api_go/architecture_test.go` prüft 1, 3 und die Richtung der Importe bei jedem `go test`. Schlägt er an,
ist der Code falsch und nicht der Test.

**Eine Ausnahme:** Die Spalte `elements.pdf_content` gehört zur Tabelle der Bibliothek, wird aber von
`sheets` geschrieben. Um sie zu trennen, müssten alle PDFs in eine eigene Tabelle umziehen.

## Etwas Neues bauen

1. Gehört es in einen vorhandenen Kontext? Meistens ja. Ein neuer lohnt sich erst, wenn etwas eigene Begriffe
   und eigene Tabellen hat.
2. Migration in `data/sql/migrations`, Abfragen in `<kontext>/persistence/queries`, dann `sqlc generate` in
   `api_go`. Ein neuer Kontext braucht einen Eintrag in `sqlc.yml`.
3. `domain`: Begriffe, Regeln, Ports, mit Tests ohne Datenbank.
4. `services`: der Anwendungsfall. Tests gegen einfache Attrappen lohnen sich, wo etwas schiefgehen kann
   (`schedule/services/services_test.go`).
5. `persistence`, dann Controller, Route und `wiring`.
6. Ein Test über HTTP in `api_go/tests`.
7. Neue Kontexte und Adapter in `architecture_test.go` und in der Tabelle oben eintragen.
