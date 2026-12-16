# GoComal

COMAL-80-Interpreter in Go für den PC. Bildungsprojekt: zuerst der Sprachkern auf dem PC, später ein Interpreter in 6502-Assembler für die W6502SBC.

Bedienung und Sprachumfang: [doc/benutzer.md](doc/benutzer.md) · English: [doc/manual.md](doc/manual.md). OpenComal-Referenz (nicht alles umgesetzt): [doc/opencomal.md](doc/opencomal.md).

## Start

Mit Go 1.27 oder neuer (siehe [go.mod](go.mod)) im Projektverzeichnis:

```bash
go run ./cmd
```

Oder bauen und starten:

```bash
go build -o bin/gocomal ./cmd
./bin/gocomal
```

Nach dem Banner erscheint `READY>`. Eine Datei beim Start wird geladen, die Eingabe bleibt offen. `-run` führt sie aus und beendet den Prozess. `-check` prüft Syntax und Struktur (wie `SCAN`) und beendet den Prozess, ohne das Programm auszuführen. Banner und Version erscheinen in beiden Modi nur mit `-v`.

```bash
go run ./cmd examples/hello.cml
go run ./cmd -run examples/hello.cml
go run ./cmd -check examples/data.cml
```

```
> LOAD examples/hello.cml
> RUN
Hello, World
1
2
3
```

## Tests und Continuous Integration

Bei jedem Push und Pull Request führt die [CI](.github/workflows/ci.yml) auf Linux, Windows und macOS `go vet` und alle Tests mit der Go-Version aus `go.mod` aus. Dazu gehört `TestOpenComalSuite` mit den Programmen aus `examples/opencomal/`.

Auf Linux prüft die CI zusätzlich mit der aktuellen stabilen Go-Version die Formatierung und misst die Testabdeckung. Die Zusammenfassung des Laufs zeigt die Werte pro Paket und insgesamt. Das Artefakt `coverage` enthält das Profil und einen HTML-Bericht für 14 Tage.

Lokal im Projektverzeichnis:

```bash
gofmt -l .
go vet ./...
go test -count=1 -timeout=90s -covermode=atomic -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out
```

`gofmt -l .` sollte keine Dateien auflisten. Referenz vor dem Refactoring: 71,1 % der Anweisungen (Windows/amd64, Go 1.27.5, 16.12.2026). Der Wert dient zum Vergleich und ist keine Mindestgrenze.

## Was läuft

- REPL mit Programmspeicher: Zeilen 1–9999 ablegen, ersetzen, löschen; Direktmodus ohne Nummer
- Kommandos: `LOAD`, `SAVE`, `LIST` (Bereich, Prozedur, Datei), `RUN`, `NEW`, `DEL`, `RENUM`/`RENUMBER`, `EDIT`, `AUTO`, `SCAN`, `CON`, `EXIT`/`QUIT`, `TRACE`, `PAGE`, `CURSOR`
- Ausdrücke, Variablen (`a`, `n#`, `s$`), `PRINT` (inkl. `ZONE`, `TAB`, `PRINT USING`), mehrere Anweisungen je Zeile mit `;`
- Steuerung: `IF`/`ELIF`/`ELSE`, `FOR`/`DOWNTO`, `WHILE`, `REPEAT`, `CASE`, `STOP`/`END`
- `PROC`/`FUNC` mit `REF`, `CLOSED`, `IMPORT`; `DIM`, `INPUT`, `DATA`/`READ`/`RESTORE`, `GOTO`
- Dateien: `OPEN`/`CLOSE` mit `READ`, `WRITE`, `APPEND`, `RANDOM`, `READ FILE`/`WRITE FILE`, `PRINT FILE`/`INPUT FILE`, `EOF`; Fehlerbehandlung mit `TRAP`/`RETRY`
- Beispiele unter `examples/`

`PEEK`, `POKE` und `SYS` melden, dass sie auf dieser Hardwareplattform nicht unterstützt werden. Strg+C bricht `RUN` ab, `CON` setzt fort, `TRAP ESC-` schaltet den Abbruch aus. `SAVE` mit der Endung `.ccml` schreibt das Programm binär; im Speicher bleibt es Text. Details in [doc/benutzer.md](doc/benutzer.md) Abschnitt 10.

Die tokenisierte 6502-Speicherablage (Pages) aus früheren Notizen ist die spätere Zielmaschine, nicht der aktuelle PC-Interpreter.

## Aufbau

| Paket | Aufgabe |
| --- | --- |
| `cmd` | Einstieg, Banner, Eingabeschleife |
| `internal/tokenizer` | Zeile → Token |
| `internal/parser` | Token → Anweisung/Ausdruck |
| `internal/program` | Programmspeicher, Laden von Text |
| `internal/listing` | `LIST`/`SAVE`-Darstellung |
| `internal/runtime` | Auswertung und Ausführung |
| `internal/repl` | Kommandos und Direktmodus |

## Release

Neue Versionen erscheinen auf GitHub, sobald ein Tag `v*` gepusht wird. GoReleaser (`.github/workflows/release.yml`, `.goreleaser.yaml`) baut `gocomal` für Windows, Linux und macOS (amd64). Die Versionsnummer kommt aus dem Tag und steht nach dem Banner (`Version v0.1.0`). Ohne Release-Build steht dort `dev`.

```bash
git tag v0.1.0
git push origin v0.1.0
```
