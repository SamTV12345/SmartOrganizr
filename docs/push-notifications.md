# Push-Nachrichten

Hinweise aufs Handy oder den Computer, auch wenn die App geschlossen ist. Jeder schaltet sie selbst
ein: Profil → „Benachrichtigungen auf diesem Gerät“. Das gilt nur für dieses Gerät, dort lassen sich
Termine und Nachrichten auch einzeln abschalten.

## Wann kommt etwas?

| Anlass | Beispiel | An |
| --- | --- | --- |
| Termin angelegt (eine Serie zählt einmal) | „Neuer Termin: Probe“ | alle Eingeladenen |
| andere Zeit | „Verschoben: Probe“ | alle Eingeladenen |
| anderer Ort | „Neuer Ort: Probe“ | alle Eingeladenen |
| abgesagt oder wieder angesetzt | „Abgesagt: Probe“, „Findet doch statt: Probe“ | alle Eingeladenen |
| Erinnerung an eine offene Antwort | „Kommst du? Probe“ | wer noch nicht geantwortet hat |
| Chat-Nachricht | Name und Text | Empfänger |

Bei Registerterminen sind das Register und die Leitung eingeladen. Nichts kommt an den, der es selbst
ausgelöst hat, zu vergangenen Terminen und wenn sich nur Titel oder Beschreibung ändern. Eine Chat-Nachricht wird
nicht gemeldet, während man die App gerade vor sich hat (außer in Safari, das keine stillen Nachrichten erlaubt).

Neuere Hinweise zum selben Termin oder Chat ersetzen den älteren. Antippen öffnet die passende Seite.

## Voraussetzungen

- Die App muss über **https** erreichbar sein. `SMARTORGANIZR_APP_URL` sollte die https-Adresse nennen:
  Sie steht als Kontakt in den Nachrichten, Apple lehnt sonst eventuell ab. Ohne https-Adresse wird
  `SMARTORGANIZR_SMTP_FROM_ADDRESS` genommen.
- Das Backend muss nach außen auf Port 443 kommen, zu den Push-Diensten von Google, Apple und Mozilla.
- **iPhone und iPad** (ab iOS 16.4): nur, wenn die App auf dem Home-Bildschirm liegt. Die Karte im
  Profil erklärt das.

Einzustellen ist sonst nichts. Das Schlüsselpaar (VAPID), mit dem sich der Server ausweist, entsteht
beim ersten Gebrauch und liegt in der Tabelle `push_key`. Geht es verloren, melden sich die Geräte beim
nächsten Öffnen der App neu an.

## Datenschutz

Web Push läuft immer über den Dienst des Browserherstellers. Der Inhalt ist verschlüsselt, lesen kann
ihn nur das Gerät. Der Dienst sieht, dass und wann eine Nachricht kommt. Beim Abmelden wird das Gerät
gelöscht; meldet sich jemand anderes an, bekommt er nichts vom Vorgänger.

## Technik

- `messaging/services/news.go`: Jede Neuigkeit geht an offene Seiten (SSE, `messaging/live`) und an den
  Push-Dienst.
- `messaging/services/push.go` und `messaging/webpush`: Warteschlange mit 4 Arbeitern, Verschlüsselung mit `webpush-go`. Antwortet der
  Dienst mit 404 oder 410, wird das Gerät vergessen, bei 429, 5xx und Netzfehlern folgen zwei weitere
  Versuche. Die Warteschlange liegt im Speicher, ein Neustart verwirft, was noch darin steht. Verbindungen
  zu nicht öffentlichen Adressen sind gesperrt, weil die Adressen vom Browser kommen.
- `ui/public/push.js`: Teil des Service Workers, macht aus den Daten Titel und Text, in der Sprache und
  Zeitzone des Geräts.
- `ui/src/notifications/push.ts`: An- und Abmelden. Bei jedem Start wird das Gerät neu gemeldet, weil
  Browser ihre Adresse gelegentlich wechseln.

Der Service Worker läuft nur in der gebauten App, nicht mit `pnpm dev`.

| Endpunkt | |
|---|---|
| `GET /v1/push/key` | öffentlicher Schlüssel |
| `PUT /v1/push/subscriptions` | Gerät speichern oder Auswahl ändern → `{ id }`; ein neues bekommt eine Begrüßung |
| `DELETE /v1/push/subscriptions/{id}` | Gerät vergessen |

## Tests

`api_go/tests/push_test.go` (mit nachgebautem Push-Dienst, der wie ein Browser entschlüsselt),
`messaging/domain/domain_test.go`, `messaging/webpush/webpush_test.go`, `ui/src/notifications/pushText.test.ts`, `ui/e2e/push.spec.ts`. Mit den
echten Diensten von Google und Apple lässt sich das nur auf einem Gerät prüfen.
