# GoComal

COMAL-80-Interpreter in Go für den PC. Bildungsprojekt: zuerst der Sprachkern auf dem PC, später ein Interpreter in 6502-Assembler für die W6502SBC.

Bedienung und Sprachumfang: [doc/benutzer.md](doc/benutzer.md) · English: [doc/manual.md](doc/manual.md). OpenComal-Referenz (nicht alles umgesetzt): [doc/opencomal.md](doc/opencomal.md).

## Start

Go 1.19+ im Projektverzeichnis:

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

Tests: `go test ./...`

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
