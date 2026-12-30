# Vereinsinventar (`equipment`)

Instrumente, Uniformen und sonstiges Vereinseigentum mit Ausleihen. Tab
„Vereinsinventar“ im Verein (`?section=inventar`). Nicht zu verwechseln mit
`inventory` im Code: Das ist die Inventur der Noten.

## Datenmodell (Migration 00041)

- `club_equipment`: Art (`INSTRUMENT`, `UNIFORM`, `OTHER`), Bezeichnung,
  Hersteller/Modell, Seriennummer, Inventarnummer, Größe (nur Uniform),
  Zustand/Notiz, nächste Wartung, ausgemustert. Die Inventarnummer ist optional
  und je Verein eindeutig (`uniq_club_equipment_number`).
- `club_equipment_loan`: eine Zeile je Ausleihe, bleibt nach der Rückgabe stehen.
  - `open_marker` ist berechnet: 1 bei offener Ausleihe, sonst NULL. Der
    Unique-Key `(equipment_id, open_marker)` lässt so nur **eine** offene
    Ausleihe zu, auch bei gleichzeitigen Anfragen.
  - `borrower_name` hält den Namen zum Zeitpunkt der Ausleihe fest. Er bleibt,
    wenn das Mitglied austritt oder das Konto gelöscht wird (`user_id` wird NULL).

Ausgemustertes wird nicht verliehen, Verliehenes nicht ausgemustert. Beides
prüft das jeweilige SQL-Statement selbst.

## API (`/api/v1/clubs/{clubId}/equipment`)

| Route | Wer | Zweck |
| --- | --- | --- |
| `GET /` | Leitung | Liste mit offener Ausleihe |
| `POST /`, `PUT /{id}` | Leitung | anlegen, ändern, ausmustern |
| `GET /{id}/loans` | Leitung | Ausleihhistorie |
| `POST /{id}/loans` | Leitung | verleihen: `userId` **oder** `borrowerName` |
| `POST /{id}/loans/{loanId}/return` | Leitung | zurücknehmen |
| `GET /mine` | Mitglieder | nur die eigenen Ausleihen |

Tage sind `YYYY-MM-DD`. Konflikte (Nummer vergeben, schon verliehen,
ausgemustert, schon zurück) liefern 409; die UI übersetzt den Text.

## Rechte

Leitung heißt wie überall `canManage`: Leiter und Co-Leiter. Schatzmeister und
Schriftführer haben im bestehenden Rollenmodell keine Verwaltungsrechte und
sehen deshalb wie normale Mitglieder nur ihre eigenen Ausleihen. Die Notizen der
Leitung zu Gegenstand und Ausleihe stehen nicht in `/mine`.

## Grenzen

- Status, Suche und Übersichtszahlen berechnet das Frontend (`utils/Equipment.ts`).
- Eine Ausleihe lässt sich nach dem Eintragen nur zurücknehmen, nicht ändern.
- Gegenstände werden ausgemustert, nicht gelöscht.
- Wer ausgetreten ist, sieht die eigenen Ausleihen nicht mehr.
- Keine Fotos, Benachrichtigungen oder CSV.
