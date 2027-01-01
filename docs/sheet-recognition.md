# Noten aus Fotos lesen

Auf der Seite eines Stücks: Karte „Noten“. Fotos auswählen oder das hinterlegte PDF nehmen, nach
etwa einer halben Minute pro Seite stehen die Noten neu gezeichnet da. Schiefe, gewölbte und
schattige Fotos sind kein Problem. Alles läuft im eigenen Backend, es wird nichts verschickt.

## Ablauf

1. **Browser** (`ui/src/utils/sheetPages.ts`): verkleinert Fotos auf 3000 px, wendet die Drehung aus
   dem Handy an und zeichnet PDF-Seiten als Bild. Höchstens 20 Seiten.
2. **Backend** (`api_go/sheets`, siehe `architecture.md`): merkt sich den Auftrag und arbeitet im Hintergrund,
   immer nur ein Stück gleichzeitig. Der Browser fragt alle 3 Sekunden nach.
3. **Erkennung** (`api_go/omr`): Bild → MusicXML, siehe unten.
4. **Anzeige** (`ui/src/components/notes/MusicXmlView.tsx`): OpenSheetMusicDisplay zeichnet das
   MusicXML passend zur Breite.

| Endpunkt | |
|---|---|
| `GET /v1/elements/notes/{id}/score` | `{ available, status, error?, musicXml? }`, Status leer, `RUNNING`, `DONE`, `FAILED` |
| `POST …/score` | Formular mit `files` (JPEG/PNG, in Reihenfolge) → 202. Hat das Stück noch keine Seiten, werden die Fotos zu seinen Seiten |
| `PUT …/score` | `{ musicXml }`: von Hand korrigierte Fassung → 204; 409, solange gelesen wird |
| `DELETE …/score` | entfernt die gelesenen Noten |

## Stimmen aus dem Notenarchiv

Für Stimmen des Vereins gibt es dieselben vier Endpunkte unter
`/v1/clubs/{club}/scores/{werk}/parts/{stimme}/notes`. Lesen lassen, korrigieren und entfernen dürfen
Leitung und Co-Leitung, ansehen, transponieren, anhören und spielen jedes Mitglied.

- **Alle Stimmen lesen** (`ui/src/components/club/PartNotes.tsx`) schickt die PDFs aller noch nicht
  gelesenen Stimmen nacheinander an den Server. Der arbeitet sie der Reihe nach ab.
- Jede Stimme hat eine eigene Seite (`ui/src/pages/PartNotesView.tsx`). Im Spielmodus schaltet derselbe
  Knopf wie bei eigenen Stücken zwischen PDF und gelesenen Noten um, auch im Programm eines Termins.
- Wofür die Noten geschrieben sind, kommt aus dem Namen der Stimme („Klarinette in B“). Bis jemand
  etwas auswählt, bleibt alles wie gedruckt.
- Im Browser steht der Schlüssel aus `ui/src/player/notePdf.ts` für ein Notenblatt, egal ob eigenes
  Stück oder Stimme. Tempo, Anmerkungen, Transponieren und Offline-Kopien benutzen denselben.

## Spielen und Transponieren

- **Spielmodus** (`ui/src/pages/PlayerView.tsx`, `ui/src/score/ScorePages.tsx`): Stücke ohne PDF
  zeigen gleich die gelesenen Noten, bei Stücken mit PDF schaltet ein Knopf um. Eine Seite sieht aus wie
  ein A4-Blatt (`ui/src/score/pageLayout.ts`): Ein Tablet zeigt hochkant ein ganzes Blatt, quer zwei
  nebeneinander, ein Handy so viele Zeilen, wie lesbar hineinpassen. Die Zeilen verteilen sich über die
  ganze Höhe. Die Notengröße ist einstellbar, 100 % entspricht dem gedruckten Blatt. Anmerkungen gibt es nur auf dem
  PDF, weil sie an einer festen Stelle der Seite hängen.
- **Transponieren** (`ui/src/score/transpose.ts`): „Noten geschrieben für“ und „Du spielst“
  (klingend, B, Es, F) ergeben das Intervall, dazu ganze Oktaven. Gerechnet wird im Quintenzirkel,
  damit aus Fis nicht Ges wird; Tonarten mit mehr als sechs Vorzeichen werden umgedeutet. Die
  gespeicherten Noten ändern sich nicht.
- **Auf allen Geräten gleich**: Transponierung und ob PDF oder gelesene Noten erscheinen, merkt sich der
  Server je Nutzer und Stück (`/v1/sheet-view`, Tabelle `sheet_view`). Offline Geändertes wird später
  gesendet (`ui/src/score/sheetViews.ts`). Größe der Noten und ein oder zwei Seiten gelten je Gerät.
- **Offline** (`ui/src/offline/scoreStore.ts`): „Für offline speichern“ nimmt die gelesenen Noten mit.

## Exportieren

„Exportieren“ speichert die Noten so, wie sie gerade zu sehen sind, als MusicXML
(`ui/src/score/exportMusicXml.ts`). MuseScore, Finale, Sibelius und Dorico öffnen die Datei direkt.
Der Titel des Stücks steht darin, und `<transpose>` sagt dem Programm, wie die Noten klingen. Auch
transponiert klingt die Datei deshalb wie das Original.

## Korrigieren

Auf der Seite des Stücks „Korrigieren“ wählen und eine Note antippen (`ui/src/score/ScoreEditor.tsx`).
Pfeiltasten wählen und verschieben, Entf löscht, Strg+Z macht rückgängig.

- `ui/src/score/edit.ts` ändert das MusicXML so, wie es gedruckt ist: Ein Vorzeichen gilt bis zum Ende
  des Takts und über einen Haltebogen hinweg, eine Tonart bis zur nächsten. Der Klang (`<alter>`)
  wird daraus neu berechnet.
- Passt nach einer neuen Länge der Takt nicht, steht dort „1/8 zu kurz“ oder „zu lang“.
- Beim Korrigieren sind die Noten immer untransponiert, damit man sie mit dem Blatt vergleichen kann.
- Gespeichert wird 0,6 Sekunden nach der letzten Änderung und beim Verlassen der Seite
  (`useScoreDraft.ts`). Korrigierte Noten tragen das Feld `corrected` im MusicXML; vor einem neuen
  Lesen fragt die Seite dann nach.
- `drawnNotes.ts` ordnet jeder Note im MusicXML ihre Zeichnung zu, über Takt, Stimme, Zeitpunkt und
  Tonhöhe. Pausen über mehrere Takte lassen sich nicht einzeln wählen, ebenso wenig Taktart,
  Schlüssel, Wiederholungen und Lautstärken.

## Anhören

„Anhören“ gibt es auf der Seite des Stücks und im Spielmodus, wo die Seiten mitblättern.

- `playback.ts` macht aus dem MusicXML eine Liste von Klängen: Wiederholungen mit Klammern 1 und 2,
  Haltebögen, Vorschläge, Staccato, Akzente und Lautstärken. Ein gewählter Abschnitt läuft ohne
  Wiederholungen durch.
- `scorePlayer.ts` spielt sie mit Web Audio, ohne Klangdateien und damit auch offline.
- Es klingt so, wie es auf dem Instrument klingt, für das die Noten geschrieben sind (B −2, Es −9,
  F −7 Halbtöne), egal wohin transponiert wird.
- Das Tempo ist das gespeicherte Tempo des Stücks und gilt auch fürs Metronom. Solange keins gespeichert
  ist, zählt die erste gedruckte Tempoangabe. Gezählt wird in
  Vierteln, bei 2/2 in Halben, bei 6/8 in punktierten Vierteln.

Tabelle `note_score` mit der ID des Stücks oder der Stimme, verschwindet mit ihnen. Schlägt ein neuer Versuch fehl, bleibt das letzte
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
| Texte lesen | `marks.go` | die Netze für Text (siehe `text-recognition.md`) lesen Tempoangaben, Wörter wie „Grandioso“ und eingerahmte Buchstaben; danach werden sie aus dem Bild entfernt, damit die nächsten Netze sie nicht für Noten halten |
| Lesen | `read.go` | Netze `encoder` und `decoder` nennen Zeichen für Zeichen: Note, Tonhöhe, Vorzeichen, Bogen, Balken |
| Zahlen | `numbers.go` | Netz `numbers` liest Taktart und Mehrtaktpausen |
| Notenblatt | `score.go`, `musicxml.go` | Takte, Stimmen, Haltebögen, Triolen, Wiederholungen → MusicXML |

`omr/nn` rechnet die Netze: ONNX-Leser, die rund 35 benutzten Operationen und ein Matrixkern in
Assembler (AVX2 und NEON, sonst reines Go). Verglichen mit ONNX Runtime weichen die Ausgaben
der Bildnetze höchstens um 0,0002 ab, der Decoder nennt dieselben Zeichen.

## Betrieb

- `go run ./omr/getmodels <Ordner>` lädt die Netze (175 MB mit denen für Text, mit Prüfsumme). Im Docker-Image liegen
  sie unter `/models`.
- `SMARTORGANIZR_OMR_MODELS` (`omr.models`) nennt den Ordner. Fehlt er, ist die Karte ausgeblendet.
- Speicher: während des Lesens bis etwa 900 MB, danach wird er freigegeben. Ein Limit am Pod muss
  das zulassen, sonst beendet Kubernetes das Backend.
- Dauer auf 2 Kernen: 30 s für eine halbvolle, 45 s für eine sehr volle Seite.
- **Die CPU braucht AVX2 und FMA**, sonst dauert alles rund zehnmal so lang (gemessen: 252 statt 25 s für
  dasselbe Foto). Proxmox reicht sie mit dem voreingestellten CPU-Typ `x86-64-v2-AES` nicht an die VM
  weiter, mit `host` schon. Danach die VM ganz aus- und wieder einschalten. Fehlen die Befehle, steht
  beim Start eine Warnung im Log; `grep -c avx2 /proc/cpuinfo` zeigt es auch.

## Güte

Gemessen an zwei selbst gesetzten Stimmen (390 Noten und Pausen), jeweils künstlich „fotografiert“:
bis 15° gedreht, gewölbt, dunkel, unscharf, klein im Bild oder mit wenig Auflösung. Alle Noten waren
richtig. Beim einzigen echten Foto (Klavier) stimmten 55 von 56 Takten mit homr überein; im
anderen hatte homr sich verlesen. Mit echten Marschnoten ist noch nicht gemessen.

Nicht erkannt werden Handschrift, Crescendo-Gabeln, Coda/Segno und Schlagzeugnoten. Fotos, die um 90° gedreht gespeichert sind, müssen vorher gedreht
werden.

### Texte um die Noten

`marks.go` ordnet jeden Text der nächsten Zeile und dort der Note zu, an der er beginnt:

- **Tempo**: „♩ = 68“ in Halben, Vierteln oder Achteln, auch punktiert. Die Note vor dem „=“ kennt das
  Textnetz nicht, sie wird an Kopf, Hals, Fähnchen und Punkt erkannt.
- **Übungszeichen**: Rahmen über der Zeile mit Buchstaben, Zahlen oder „Trio“.
- **Triller**: meldet das Lesenetz selbst; steht ein „tr“ im Text und fehlt der Triller, wird er ergänzt.
  Klebt er am Text daneben („trpoco rit.“), werden beide getrennt.
- **Fermaten** hält das Lesenetz nach Trillern gern für einen weiteren. `fermata.go` sieht deshalb im Bild
  nach: Ein kleiner Bogen mit einem Punkt darin ist eine Fermate.
- **Wörter**: alles ab drei Buchstaben, dazu „a 2“, „D.C.“. Über der ersten Zeile eines Blatts zählen Titel
  und Namen nicht dazu.

Gemessen an zwei selbst gesetzten Blättern in zwei Notenschriften, je drei „Fotos“ und das saubere Bild: Alle
Tonhöhen, Notenwerte und Tempoangaben stimmten. Bekannte Fehler: Auf einem Foto wurde
ein Mordent zum Triller, und ein eingerahmtes „Trio“ stand auf Fotos ohne Rahmen da. Mit echten Noten
ist noch nicht gemessen.

## Tests

`go test ./omr/...` prüft Rechenkern, Zeilensuche und Notensatz; mit gesetztem
`SMARTORGANIZR_OMR_MODELS` auch ein ganzes Foto (`testdata/trumpet.jpg`), bei dem jede Note stimmen
muss, und eins mit Texten, Trillern und Übungszeichen (`testdata/marks.jpg`). `ui/e2e-full/score.spec.ts` geht den ganzen Weg im Browser. `ui/e2e/read-notes.spec.ts` prüft
Spielmodus, Transponieren und Offline, `ui/e2e/correct-notes.spec.ts` Korrigieren und Anhören. Alles läuft in der CI, der
Rechenkern zusätzlich auf ARM.
