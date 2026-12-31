# Architektur des Backends

Das Backend ist ein Programm, innen aber in **Kontexte** geteilt (Domain-Driven Design), und jeder Kontext
hat **Schichten**, die nur nach innen zeigen (hexagonal). Vorbild ist PodFetch. Der Umbau läuft Kontext für
Kontext, siehe [Stand](#stand).

## Ein Kontext von innen nach außen

Am Beispiel `api_go/sheets`, also allem, was auf dem Notenblatt steht:

| Schicht | Aufgabe | Darf kennen |
|---|---|---|
| `domain` | Begriffe und Regeln: gültige Seitenfolge, erlaubtes Tempo, wann Noten korrigiert werden dürfen. Dazu die Schnittstellen („Ports“) zu Speicher und Werkzeugen | nur `kernel`, `platform/fault`, Standardbibliothek |
| `services` | Anwendungsfälle: wer darf was, in welcher Reihenfolge | `domain` |
| `persistence` | Speicher in MySQL, eigene Abfragen in `persistence/queries`, daraus erzeugt `persistence/sqlc` | `domain`, Datenbank |
| `pdf`, `recognition` | weitere Adapter: pdfcpu und die neuronalen Netze aus `omr` | `domain`, ihr Werkzeug |

Darum herum:

- `controllers/sheets.go`: HTTP. Liest die Anfrage, ruft einen Anwendungsfall, schreibt die Antwort.
- `wiring`: setzt alles zusammen. Der einzige Ort, der alle Kontexte kennt.
- `kernel`: nur die Typen der IDs, damit niemand eine Vereins-ID als Stück-ID übergibt.
- `platform/fault`: Fehler mit Art (`NotFound`, `Conflict`, …). `controllers/problem.go` macht daraus den
  HTTP-Status. Alles ohne Art ist ein interner Fehler: Er steht im Log, der Browser bekommt nur einen 500.
- `platform/mysqltx`: führt mehrere Änderungen in einer Transaktion aus.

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
`sheets` geschrieben. Sie zieht mit dem Kontext `library` um. Und `service/pdfService.go` nutzt zum
Zusammenfügen von PDFs direkt `sheets/pdf`.

## Stand

| Kontext | Inhalt | Stand |
|---|---|---|
| `sheets` | gelesene Noten, Seiten, Anmerkungen, Tempo, Texterkennung | umgebaut |
| `library` | Ordner, Stücke, Personen, Inventar, Konzerte | `service/`, `controllers/`, `db/` |
| `archive` | Notenarchiv des Vereins, Stimmen | wie oben |
| `clubs` | Vereine, Mitglieder, Register, Einladungen, Dateien, Pinnwand, Instrumente | wie oben |
| `schedule` | Termine, Zusagen, Programm, Anwesenheit, Besetzung, Aushilfen, Dirigieren, Kalender | wie oben |
| `messaging` | Chat, Push, Live-Verbindung | wie oben |
| `identity` | Nutzer, Keycloak | wie oben |
| `assistant` | KI, Wikidata | wie oben |

Bis ein Kontext umgebaut ist, bleibt er, wie er ist. Neuer Code in einem umgebauten Kontext folgt den Regeln.

## Den nächsten Kontext umbauen

1. Abfragen aus `data/sql/queries/query.sql` nach `<kontext>/persistence/queries` verschieben, in
   `sqlc.yml` einen Eintrag anlegen, `sqlc generate`.
2. `domain`: Begriffe, Regeln, Ports. Jede Prüfung aus Controller und Service gehört hierher.
3. `services`: Anwendungsfälle, mit Tests gegen einfache Attrappen statt Datenbank (`sheets/services/services_test.go`).
4. `persistence` und weitere Adapter.
5. Controller auf die Anwendungsfälle umstellen, in `wiring` verbinden, alten Code löschen.
6. In `architecture_test.go` den Kontext, seine Tabellen und Adapter eintragen, hier den Stand ändern.

Die API ändert sich dabei nicht: `swag init` darf keinen Unterschied ergeben, und `api_go/tests` prüft über
HTTP dasselbe wie vorher. Ein Kontext ist ein Pull Request.
