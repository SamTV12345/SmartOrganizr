# Metronom und Stimmgerät im Spielmodus

Knopf mit dem Metronom in der Player-Leiste. Code: `ui/src/player/practice/`.

## Metronom

- Tempo 30–250 (Eingabe, +/−, Tippen), 1–12 Schläge pro Takt, erster Schlag betont, Ton abschaltbar.
- `beatScheduler.ts` rechnet auf der Uhr von Web Audio und gibt Schläge 150 ms im Voraus aus.
  `metronome.ts` weckt ihn per Intervall; das Intervall bestimmt nicht den Takt.
- Läuft beim Umblättern und Stückwechsel weiter, stoppt beim Verlassen des Spielmodus.
  Ist das Fenster zu, zeigen Punkte am unteren Rand den Schlag; Tippen darauf öffnet es wieder.

## Tempo speichern

Änderungen werden ohne Speichern-Knopf übernommen. Hat ein Stück kein gespeichertes Tempo, bleibt
das zuletzt eingestellte stehen, ohne für das neue Stück gespeichert zu werden.

- Tabelle `note_tempo` (`user_id`, `pdf_key`, `bpm`, `beats_per_bar`); `pdf_key` wie bei `sheet_annotation`.
- `GET /v1/note-tempo?key=…` → `{ key, tempo?: { bpm, beatsPerBar } }`
- `PUT /v1/note-tempo` mit `{ key, bpm, beatsPerBar }` → 204
- Rechte wie bei den Anmerkungen: Jeder liest und schreibt nur eigene Zeilen. Ob das PDF existiert
  oder zugänglich ist, wird nicht geprüft. Höchstens 20 000 Einträge pro Nutzer.
- Offline (`ui/src/offline/noteTempoStore.ts`): Jede Änderung liegt sofort in IndexedDB (Store `meta`)
  und wird gesendet, sobald der Server erreichbar ist. „Für offline speichern“ lädt die Tempi mit.

## Stimmgerät

- `pitchDetection.ts`: Tonhöhe nach McLeod (normierte Differenzfunktion per FFT), 26–4300 Hz, Fenster ca. 170 ms.
- Kammerton a¹ 415–466 Hz (Standard 442), gemerkt pro Gerät.
- Transposition zeigt den notierten Ton: B +2, Es +9 (Altsaxophon), F +7 Halbtöne. Bei anderen
  Instrumenten derselben Stimmung (Tenorsaxophon, Es-Klarinette) stimmt der Name, nicht die Oktave.
- Der Ton bleibt im Browser. Das Mikrofon ist nur an, solange der Reiter offen ist.

## Grenzen

- Das Mikrofon braucht HTTPS.
- Auf iPhone/iPad kann der Stummschalter auch das Metronom stummschalten.
- Laufen beide, hört das Stimmgerät die Klicks mit.
- Auf schmalen Displays lässt sich die Player-Leiste seitlich schieben.
