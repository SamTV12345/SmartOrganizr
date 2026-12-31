# Noten aus Fotos lesen

Auf der Seite eines Stücks: Karte „Noten“. Fotos auswählen oder das hinterlegte PDF nehmen, nach
etwa einer halben Minute pro Seite stehen die Noten neu gezeichnet da. Schiefe, gewölbte und
schattige Fotos sind kein Problem. Alles läuft im eigenen Backend, es wird nichts verschickt.

## Ablauf

1. **Browser** (`ui/src/utils/sheetPages.ts`): verkleinert Fotos auf 3000 px, wendet die Drehung aus
   dem Handy an und zeichnet PDF-Seiten als Bild. Höchstens 20 Seiten.
2. **Backend** (`service/noteScoreService.go`): merkt sich den Auftrag und arbeitet im Hintergrund,
   immer nur ein Stück gleichzeitig. Der Browser fragt alle 3 Sekunden nach.
3. **Erkennung** (`api_go/omr`): Bild → MusicXML, siehe unten.
4. **Anzeige** (`ui/src/components/notes/MusicXmlView.tsx`): OpenSheetMusicDisplay zeichnet das
   MusicXML passend zur Breite.

| Endpunkt | |
|---|---|
| `GET /v1/elements/notes/{id}/score` | `{ available, status, error?, musicXml? }`, Status leer, `RUNNING`, `DONE`, `FAILED` |
| `POST …/score` | Formular mit `files` (JPEG/PNG, in Reihenfolge) → 202 |
| `DELETE …/score` | entfernt die gelesenen Noten |

Tabelle `note_score`, verschwindet mit dem Stück. Schlägt ein neuer Versuch fehl, bleibt das letzte
gute Ergebnis stehen. Nach einem Neustart gelten laufende Aufträge als fehlgeschlagen.

## Erkennung (`api_go/omr`)

Reines Go ohne cgo, Python oder Zusatzdienst. Vier neuronale Netze von
[homr](https://github.com/liebharc/homr) und viele seiner Regeln (AGPL-3.0 wie SmartOrganizr,
Gewichte CC BY-SA 4.0):

| Schritt | Datei | |
|---|---|---|
| Schatten ausgleichen | `image.go` | CLAHE wie im Training der Netze |
| Seite ansehen | `recognizer.go` | Netz `segment` ordnet jeden Bildpunkt ein: Notenlinie, Notenkopf, … Füllt das Blatt nur einen Teil des Fotos, wird näher herangegangen |
| Notenzeilen verfolgen | `staves.go` | sucht in 8 px breiten Streifen fünf Linien im gleichen Abstand und verbindet sie; folgt so jeder Drehung und Wölbung |
| Geradeziehen | `page.go` | jede Zeile wird zu einem Bild von 1280 × 256 px, Taktstriche senkrecht |
| Lesen | `read.go` | Netze `encoder` und `decoder` nennen Zeichen für Zeichen: Note, Tonhöhe, Vorzeichen, Bogen, Balken |
| Zahlen | `numbers.go` | Netz `numbers` liest Taktart und Mehrtaktpausen |
| Notenblatt | `score.go`, `musicxml.go` | Takte, Stimmen, Haltebögen, Triolen, Wiederholungen → MusicXML |

`omr/nn` rechnet die Netze: ONNX-Leser, die rund 35 benutzten Operationen und ein Matrixkern in
Assembler (AVX2 und NEON, sonst reines Go). Verglichen mit ONNX Runtime weichen die Ausgaben
der Bildnetze höchstens um 0,0002 ab, der Decoder nennt dieselben Zeichen.

## Betrieb

- `go run ./omr/getmodels <Ordner>` lädt die Netze (160 MB, mit Prüfsumme). Im Docker-Image liegen
  sie unter `/models`.
- `SMARTORGANIZR_OMR_MODELS` (`omr.models`) nennt den Ordner. Fehlt er, ist die Karte ausgeblendet.
- Speicher: während des Lesens bis etwa 900 MB, danach wird er freigegeben. Ein Limit am Pod muss
  das zulassen, sonst beendet Kubernetes das Backend.
- Dauer auf 2 Kernen: 25 s für eine halbvolle, 40 s für eine sehr volle Seite.

## Güte

Gemessen an zwei selbst gesetzten Stimmen (390 Noten und Pausen), jeweils künstlich „fotografiert“:
bis 15° gedreht, gewölbt, dunkel, unscharf, klein im Bild oder mit wenig Auflösung. Alle Noten waren
richtig. Beim einzigen echten Foto (Klavier) stimmten 55 von 56 Takten mit homr überein; im
anderen hatte homr sich verlesen. Mit echten Marschnoten ist noch nicht gemessen.

Nicht erkannt werden Handschrift, Texte (Tempo, Übungsbuchstaben), Crescendo-Gabeln,
Coda/Segno und Schlagzeugnoten. Fotos, die um 90° gedreht gespeichert sind, müssen vorher gedreht
werden.

## Tests

`go test ./omr/...` prüft Rechenkern, Zeilensuche und Notensatz; mit gesetztem
`SMARTORGANIZR_OMR_MODELS` auch ein ganzes Foto (`testdata/trumpet.jpg`), bei dem jede Note stimmen
muss. `ui/e2e-full/score.spec.ts` geht den ganzen Weg im Browser. Beides läuft in der CI, der
Rechenkern zusätzlich auf ARM.
