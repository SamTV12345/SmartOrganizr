# Seiten eines Stücks

Ein Stück besteht aus Fotos und PDFs, auch gemischt. Der Server macht daraus ein einziges PDF.

- **Beim Anlegen** (`ui/src/components/CreateFolderOrNote.tsx`): mehrere Fotos oder PDFs wählen und
  ordnen. Aus der ersten Seite kommen Titel, Komponist, Arrangeur und Beschreibung
  (`useFirstPage.ts`, `titlePage.ts`), die Seitenzahl wird gezählt. Selbst Getipptes bleibt stehen.
  Erst wird das Stück gespeichert, dann die Seiten. Schlägt das Hochladen fehl, macht ein zweites
  „Speichern“ dort weiter und legt kein zweites Stück an.
- **Später**: „Seiten hinzufügen“ auf der Seite des Stücks und im Ordner (`AddPagesDialog.tsx`), dort
  lassen sich die alten Seiten auch ersetzen. „Seiten ordnen“ verschiebt und löscht (`PageOrder.tsx`);
  Anmerkungen wandern mit ihrer Seite.

| Endpunkt | |
|---|---|
| `POST /v1/elements/notes/{id}/pages` | Formular mit `files` (PDF, JPEG, PNG), hängt an; `?replace=true` ersetzt |
| `PUT /v1/elements/notes/{id}/pages` | `{ order: [3, 1] }`: diese Seiten in dieser Reihenfolge, der Rest wird gelöscht |
| `GET /v1/elements/{id}/pdf` | immer ein PDF |

Fehler: 415 kein PDF oder Foto, 422 beschädigtes oder geschütztes PDF, 413 über 30 MB. Dann bleibt alles,
wie es war.

Früher wurde das Foto vom Anlegen unverändert als „PDF“ gespeichert und ließ sich deshalb nirgends öffnen.
`service/sheetPdf.go` macht solche Fotos beim Lesen zu einem PDF und dreht sie dabei richtig, alte Stücke
funktionieren also ohne Umwandlung der Datenbank.
