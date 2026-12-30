# Griffquiz (Hilfe → Instrumente → Griffquiz)

Seite `/ui/help/instruments/:id/quiz`, erreichbar über den Knopf auf der
Instrumentseite. Nur Frontend: keine API, keine Rechte, nichts wird gespeichert.

## Ablauf

1. Umfang (von/bis) und Vorzeichen wählen. Voreingestellt ist ein
   Anfängerumfang je Instrument ohne Vorzeichen.
2. Zehn Fragen: Note sehen, Griff antippen, prüfen. Bei einem Fehler stehen der
   eigene Griff und der Normalgriff nebeneinander.
3. Ergebnis; die falschen Töne lassen sich wiederholen (jeder einmal).

Jeder Ton kommt einmal dran, bevor sich einer wiederholt, und nie zweimal direkt
hintereinander. Dafür braucht der Umfang mindestens zwei Töne.

## Code

| Datei (`ui/src/`) | Inhalt |
| --- | --- |
| `instruments/quiz.ts` | Umfang, Fragenauswahl, Eingabe, Auswertung |
| `components/instruments/FingeringInput.tsx` | Griffbild mit Knöpfen über jeder Klappe |
| `components/instruments/useKeyNames.ts` | Namen der Klappen für Screenreader |
| `pages/InstrumentQuizView.tsx` | Seite |

## Wertung

- Richtig ist jeder Griff, der für den Ton in der Grifftabelle steht, auch
  Hilfsgriffe. Daten: siehe `instrument-fingerings.md`.
- Tippen wechselt offen → gedrückt → halb → offen. „Halb“ gibt es nur bei
  Löchern, die das Instrument teilweise deckt (Loch 1 bei Oboe und Fagott).
  ¼, ½ und ¾ zählen gleich.
- Bei der Posaune ist immer genau eine Zugposition aktiv, am Anfang die erste;
  das Quartventil ist unabhängig davon.

## Grenzen

- Griffe, die nicht in der Tabelle stehen, gelten als falsch, auch wenn sie
  spielbar sind.
- Vorzeichen erscheinen im Notenbild wie in der Grifftabelle immer als Kreuz.
- Ein neues Instrument braucht einen Eintrag in `BEGINNER_RANGE`
  (`quiz.ts`); sonst wird der ganze Umfang abgefragt, und der Test schlägt fehl.
