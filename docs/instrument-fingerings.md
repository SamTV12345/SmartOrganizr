# Griff- und Trillertabellen (Hilfe → Instrumente)

Statische Daten im Frontend, kein Backend. Seiten: `/ui/help` und
`/ui/help/instruments/:id`.

| Datei (`ui/src/instruments/`) | Inhalt |
| --- | --- |
| `instruments.ts` | Liste der Instrumente mit Klappenlayout |
| `openFingerings.ts` | Querflöte, Böhm-Klarinette, Saxophon |
| `reeds.ts` | Oboe, deutsche Klarinette, Fagott |
| `brass.ts` | berechnet Ventil- und Zuggriffe aus der Naturtonreihe |
| `specialTrills.ts` | Trillergriffe, die von den Normalgriffen abweichen |
| `fingering.ts` | leitet die Trillertabelle ab |

## Datenformat

Schlüssel ist die **notierte** MIDI-Note (60 = c¹), der Wert eine Liste von
Griffen, Normalgriff zuerst. Ein Griff ist eine Liste von Klappen-IDs:
`"T 1 2 3 eb"`. `1@0.5` ist ein halb gedecktes Loch, `""` heißt alles offen.
Bei Holzbläsern sind 1–3 die linke und 4–6 die rechte Hand.

## Triller

1. Gibt es einen Eintrag in `specialTrills.ts`, gilt dieser.
2. Sonst werden die Griffe beider Töne verglichen. Es ist ein Triller, wenn die
   Klappen nur geöffnet oder nur geschlossen werden und höchstens zwei bewegt
   werden. Ein Hilfsgriff zählt dabei wie eine bewegte Klappe; bei Blechbläsern
   werden nur Normalgriffe verglichen.
3. Haben beide Töne denselben Griff, ist es ein Lippentriller.
4. Sonst zeigt die Tabelle beide Normalgriffe zum Wechseln. Das heißt: Es ist
   **kein eigener Trillergriff hinterlegt**, nicht, dass es keinen gibt.

Für die deutsche Klarinette und die Oboe sind keine Spezialgriffe hinterlegt,
beim Fagott nur d–es. Neue Griffe kommen in `specialTrills.ts`.

## Quellen

- Querflöte, Böhm-Klarinette, Saxophon: `@pepperhorn/fingering-components` 0.2.2,
  MIT License, Copyright (c) 2026 Shaun Evans.
- Oboe, deutsche Klarinette, Fagott und Spezialtriller: abgeglichen mit dem
  Woodwind Fingering Guide (https://www.wfg.woodwind.org/).
- Blechbläser: berechnet; Trompete und Posaune gegen die Standardtabelle getestet.
- Notenschlüssel, Vorzeichen, Notenkopf: Umrisse aus Bravura, SIL Open Font
  License 1.1.

## Grenzen

- Fagott endet bei g¹: Darüber waren die Quellen nicht eindeutig.
- Deutsche Klarinette endet bei g³, Oboe bei f³, Saxophon bei fis³ (ohne Altissimo).
- Bei vier Ventilen gehen die Griffe unterhalb des 2-4-Griffs von einem
  kompensierten Instrument aus.
