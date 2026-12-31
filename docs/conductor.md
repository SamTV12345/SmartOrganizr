# Dirigieren

Im Spielmodus eines Termins kann eine Person die anderen führen: Öffnet sie ein Stück, springen alle
mit. Der Knopf „Dirigieren“ steht oben in der Leiste. Ihn sieht, wer den Termin verwalten darf, also
Leitung und Co-Leitung, bei Registerproben auch die Registerführung.

- **Nur Stücke, keine Seiten.** Jedes Gerät zeigt andere Stimmen und bricht anders um.
- Wer folgt, sieht unten links „Du folgst …“ und kann das dort ausschalten. Zwischendurch selbst
  blättern geht immer, erst beim nächsten Stück springt die Anzeige wieder mit.
- Wer später dazukommt oder kurz kein Netz hatte, landet beim aktuellen Stück.
- Wer die App gerade woanders offen hat, bekommt beim Beginn einen Hinweis mit Link zum Mitspielen.
  Push-Nachrichten gibt es dafür keine.
- Übernimmt jemand anderes, hört das eigene Dirigieren auf. Es endet auch beim Schließen des
  Spielmodus und nach 15 Minuten ohne Lebenszeichen.

## Technik

`/v1/clubs/{club}/events/{termin}/conduct`

| | |
|---|---|
| `GET` | `{ active, mine, mayConduct, name?, entryId? }` |
| `PUT` | `{ entryId }`: Stück aus dem Programm für alle öffnen |
| `DELETE` | das eigene Dirigieren beenden |

Der Stand liegt im Speicher des Servers (`api_go/schedule/services/conduct.go`). Nach einem Neustart meldet
sich das Gerät am Pult spätestens nach fünf Minuten oder beim nächsten Stück wieder. Änderungen gehen als
`club_event_conducted` über den Ereignisstrom an alle, die zum Termin gehören; die Geräte laden dann den
Stand neu (`ui/src/player/useConduct.ts`).
