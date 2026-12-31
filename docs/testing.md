# Tests

| Was | Befehl | Prüft |
| --- | --- | --- |
| Go | `cd api_go && go test ./...` | Regeln und Anwendungsfälle ohne Datenbank, Aufbau des Codes (`architecture.md`), API gegen ein echtes MySQL (Testcontainers, braucht Docker) |
| Vitest | `cd ui && pnpm test` | Logik der Oberfläche, Vollständigkeit und Ansprache der Übersetzungen |
| Playwright, API simuliert | `cd ui && pnpm e2e` | Einzelne Funktionen im Detail, ohne Backend |
| Playwright, echtes Backend | `cd ui && pnpm e2e:full` | Ob Oberfläche und API zusammenpassen: jede Seite und die wichtigsten Abläufe |

Alle vier laufen in der CI (`.github/workflows/build.yaml`). Das Docker-Image wird nur gebaut, wenn sie grün sind.

## Tests gegen das echte Backend

Voraussetzung ist ein leeres MySQL auf Port 3307:

```sh
docker run -d --name so-e2e-db -p 3307:3306 \
  -e MYSQL_ROOT_PASSWORD=test -e MYSQL_DATABASE=test -e MYSQL_USER=test -e MYSQL_PASSWORD=test mysql:lts
```

Playwright baut und startet das Backend selbst (`e2e-full/backend/start.sh`), ohne SSO und mit einem festen Testnutzer.
Beim ersten Mal lädt es dabei die Netze der Notenerkennung (160 MB, siehe `sheet-recognition.md`).
`e2e-full/seed.ts` legt die Testdaten über die API an. So haben sie genau die Form, die auch im Betrieb ankommt.

Jeder Test schlägt außerdem fehl, wenn auf der Seite eine Ausnahme, ein Konsolenfehler oder eine fehlgeschlagene Anfrage auftritt.

**Neue Seite?** Einen Eintrag in `PAGES` in `e2e-full/pages.spec.ts` ergänzen, mit den Angaben, die dort nicht fehlen dürfen.
