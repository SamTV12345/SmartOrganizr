# Tonleitern und Transponierhilfe (Hilfe → Tonleitern)

Statische Berechnung im Frontend, kein Backend. Seite: `/ui/help/scales`,
erreichbar über die Karte in `/ui/help`.

- **Tonleitern:** Instrument mit Stimmung, Leiter und Tonart wählen (klingend oder
  notiert). Angezeigt werden beide Tonarten mit Vorzeichen und jeder Ton mit
  Notenbild, Griff und klingender Tonhöhe.
- **Transponierhilfe:** rechnet einen notierten Ton (mit Oktavlage) oder eine Tonart
  von einem Instrument auf ein anderes um.

| Datei (`ui/src/instruments/`) | Inhalt |
| --- | --- |
| `noteNames.ts` | `Pitch` (Stammton und Vorzeichen), deutsche und englische Namen |
| `scales.ts` | Tonarten, Leitern, Transposition |
| `tunings.ts` | Instrumente mit Stimmung, verweist auf die [Grifftabellen](instrument-fingerings.md) |

## Datenmodell

- `Pitch = { step, alter }`: `step` ist die Stufe im Liniensystem (C0 = 0, c¹ = 28),
  `alter` −2 (Doppel-b) bis 2 (Doppelkreuz). Nur so lassen sich gis und as unterscheiden.
- `Transposition = { semitones, steps }`: Weg vom notierten zum klingenden Ton,
  z. B. Altsaxophon −9 Halbtöne und −5 Stufen.
- `Key = { signature, minor }`: Kreuze positiv, b negativ.

Eine neue Stimmung ist eine Zeile in `tunings.ts` und ein Name unter `scales.tuning`.

## Schreibweise

- In Dur und Moll hat jede Stufe ihren eigenen Buchstaben, auch mit
  Doppelkreuz (gis-Moll harmonisch: fisis).
- Tonarten mit mehr als sechs Vorzeichen werden umgedeutet (Cis-Dur → Des-Dur).
  Fis-/Ges-Dur und dis-/es-Moll gibt es beide.
- Melodisch Moll läuft abwärts wie natürlich Moll.
- Chromatisch: aufwärts Kreuze, abwärts b; nur der Startton behält seinen Namen.
- Einzeltöne in der Transponierhilfe werden umgedeutet, wenn sie sonst ein
  Doppelvorzeichen hätten.

## Grenzen

- Die Leiter umfasst alle ganzen Oktaven der Grifftabelle, also auch sehr hohe und
  tiefe Lagen. Gezeigt wird nur der Normalgriff.
- Die Vorzeichen stehen vor jeder Note, nicht als Generalvorzeichen am Schlüssel.
- Für Töne außerhalb der Grifftabelle zeigt die Transponierhilfe nur den Namen.

Die Vorzeichen stammen aus Bravura, SIL Open Font License 1.1.
