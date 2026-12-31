# Text auf Fotos lesen

Fotografiert man die Titelseite, füllt die App Titel, Komponist, Arrangeur und Beschreibung aus
(„Mit Kamera scannen“ beim Anlegen eines Stücks). Die Inventur erkennt damit, welches Stück auf dem
Foto ist. Gelesen wird auf dem eigenen Server, das Foto wird dabei weder gespeichert noch
weitergegeben.

## Ablauf

1. `ui/src/utils/readText.ts` verkleinert das Foto, dreht es richtig und schickt es an
   `POST /v1/text` (Formular mit `file`) → `{ lines: [{ text, confidence, x, y, width, height }] }`,
   Orte und Größen als Anteil von Breite und Höhe.
2. `api_go/omr/text.go`: Netz `textfind` markiert, wo Text steht. `textbox.go` legt gedrehte Kästen
   darum und verbindet Wörter einer Zeile. Netz `textread` liest jede Zeile, gerade gerückt und
   48 Punkte hoch.
3. `ui/src/utils/titlePage.ts` ordnet zu: größte Zeile = Titel, „arr.“, „Bearb.“, „Satz“ …
   = Arrangeur, Personenname rechts = Komponist, der Rest kommt in die Beschreibung. Was schon
   ausgefüllt ist, bleibt.

Ohne Netzverbindung oder ohne die Netze auf dem Server (503) liest der Browser selbst mit Tesseract
aus `/ui/ocr`. Das ist ungenauer. Von fremden Servern wird nichts geladen.

## Die Netze

PP-OCRv5 von [PaddleOCR](https://github.com/PaddlePaddle/PaddleOCR) (Apache-2.0), 13 MB, lateinische
Schrift mit Umlauten und Akzenten. Sie laufen auf derselben Go-Maschine wie die Notenerkennung
(`omr/nn`); die Ergebnisse weichen höchstens um 0,00005 von ONNX Runtime ab. `omr/getmodels` lädt sie
mit fester Version und Prüfsumme, `SMARTORGANIZR_OMR_MODELS` nennt den Ordner. `omr/letters.txt` sind
die Zeichen, die `textread` kennt.

## Güte

Gemessen an 20 selbst erzeugten Titelseiten, schief, schattig und verrauscht „fotografiert“, mit 94
Texten: 93 richtig (einmal fehlte „1.“ vor „Posaune“), Tesseract 64. Aus Notenzeilen entstand kein
falscher Text. Mit echten Fotos ist noch nicht gemessen. Dauer 3 bis 6 Sekunden auf 2 Kernen.

Nicht gelesen werden Handschrift und Text, der um mehr als 45° gedreht ist.

## Und die KI?

„Mit KI erkennen“ schickt das Foto weiterhin an das eingestellte Sprachmodell, wenn eines
eingerichtet ist. Die Inventur fragt es nur, wenn der gelesene Text kein Stück sicher trifft.

## Tests

`omr/text_test.go` (ein ganzes Foto, wenn die Netze da sind), `tests/text_test.go`,
`ui/src/utils/titlePage.test.ts`, `ui/e2e/scan-title.spec.ts` und `ui/e2e-full/flows.spec.ts`.
