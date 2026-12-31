# Sammel-PDF aufteilen

Notenarchiv des Vereins, beim Werk „Sammel-PDF aufteilen“ (Leiter und Co-Leiter): ein PDF mit allen
Stimmen auswählen. Die App liest die Überschriften, schlägt Namen, Register und Seiten vor, und nach
dem Prüfen wird jede Stimme als eigenes PDF hochgeladen.

Alles läuft im Browser, das ganze PDF wird nie übertragen. Deshalb gilt die Grenze von 25 MB nur für
die einzelne Stimme. Neue Endpunkte gibt es nicht, benutzt wird `POST …/scores/{id}/parts`.

## Ablauf (`ui/src/scoreSplit`)

1. `collection.ts` öffnet das PDF mit pdf.js und zeichnet jede Seite. Fast weiße Seiten gelten als
   leer. Höchstens 300 Seiten.
2. Text der oberen 28 %: aus dem PDF selbst, bei Scans per Texterkennung (`ocr.ts`, tesseract.js).
3. `partName.ts` erkennt Namen von Stimmen: Instrument (deutsch, englisch, teils französisch und
   italienisch, auch mit einzelnen falsch gelesenen Buchstaben), Nummer, Art (Alt, Tenor, Bass) und
   Stimmung.
4. `suggestParts.ts` wählt je Seite die beste Überschrift. Texte, die auf den meisten Seiten stehen,
   sind Titel („Trumpet Voluntary“) und zählen nicht. Steht dieselbe Stimme noch einmal da oder gar
   kein Name, gehört die Seite zur Stimme davor.
5. `SplitDialog.tsx` zeigt die Vorschläge neben der gedruckten Überschrift. Seiten lassen sich
   abtrennen, zur vorigen Stimme nehmen und weglassen. Ohne Namen kein Hochladen.
6. pdf.js schneidet die Seiten heraus (`extractPages`), ohne sie neu zu komprimieren.

## Texterkennung

Programm und deutsche Sprachdaten (5 MB) liegen unter `/ui/ocr` und kommen beim Bauen aus npm
(`rsbuild.config.ts`). Es wird nichts von fremden Servern geladen. Deutsch reicht auch für englische
und italienische Namen.

## Grenzen

- Dauer bei Scans etwa eine Sekunde pro Seite.
- Gemessen an 37 selbst erzeugten Scans (verschiedene Schriften, schief, grau, etwa 145 dpi): 37
  Stimmen richtig getrennt. Mit echten Notensätzen ist noch nicht gemessen.
- Mehrere Exemplare derselben Stimme hintereinander werden zu einer zusammengefasst.
- Abkürzungen („1. Trp.“) und Handschrift werden nicht erkannt, solche Stimmen sind von Hand zu
  benennen.
- Um 90° gedrehte Seiten müssen vorher gedreht werden.

## Tests

`src/scoreSplit/suggestParts.test.ts` (Namen und Aufteilung), `e2e/split-score.spec.ts` (digitales
PDF und Scan, Ändern, Handy) und `e2e-full/flows.spec.ts` (mit echtem Backend).
