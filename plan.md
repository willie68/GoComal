# Plan: GoComal

Bezug für den Sprachumfang: [COMAL im C64-Wiki](https://www.c64-wiki.de/wiki/Comal), Abschnitt Sprachkern (COMAL-80), nicht die C64-Grafik-, Sprite- und Sound-Erweiterungen und nicht der volle OpenComal-Umfang aus `doc/opencomal.md`.

Handbücher: [doc/benutzer.md](doc/benutzer.md), [doc/manual.md](doc/manual.md). Überblick: [README.md](README.md).

## Ist-Zustand

Der erste Meilenstein ist erledigt: ein Terminal, in dem ein COMAL-Programm als Textdatei geladen und ausgeführt wird.

```
LOAD "examples/hello.cml"
RUN
```

Vorhanden sind REPL, Tokenizer, Parser, Programmspeicher, Listing und Runtime. `go test ./...` deckt Tokenizer, Parser, Programm, REPL und Interpreter ab; unter `examples/` liegen kurze Programme für die Kernfälle.

Die REPL unterscheidet:

- Zeile beginnt mit einer Zahl von 1 bis 9999: Ablegen, Ersetzen oder Löschen (nur Nummer)
- sonst: sofort ausführen (Direktmodus) bzw. Kommando

`LOAD`/`SAVE` arbeiten mit Text (Rolle von `ENTER` auf dem C64). `RUN` prüft die Struktur und führt ab der kleinsten Zeilennummer aus. `LIST` rückt ein und schreibt Schlüsselwörter groß. `EXIT` beendet die REPL (PC-Erweiterung; im Kern heißt das `QUIT`).

### Aufbau im Code

| Paket | Aufgabe |
| --- | --- |
| `tokenizer` | Zeile → Tokenfolge (Art, Text, Spalte) |
| `program` | Geordnete Zeilen, Einfügen/Löschen, Laden als Text |
| `parser` | Tokenfolge → Anweisung oder Ausdruck |
| `listing` | Formatierung für `LIST`/`SAVE` |
| `runtime` | Werte, Variablenraum, Auswertung, Ausführung, Strukturprüfung |
| `repl` | Verteilung: Programmzeile, Kommando, Direktmodus |

`cmd/main.go` bleibt dünn: Banner, Eingabe, Aufruf der Session.

Zahlen: Ganzzahlvariablen (`#`) −32768 bis 32767; Gleitkomma als `float64`; lesbare Ausgabe (`PRINT 1/2` → `0.5`). Unbekannte Variablen und falsche Typzuweisungen sind Fehler.

### Umgesetzt (Sprachkern und darüber)

**Stufe A:** Kommentare `//`, Zahlen, Zeichenketten, Namen mit `$`/`#`, Operatoren und Vorrang, Zuweisung `:=`/`=`, `PRINT`, Kommandos `LOAD`/`LIST`/`NEW`/`RUN`/`EXIT`

**Stufe B:** `IF`/`ELIF`/`ELSE`/`ENDIF`, `FOR`/`DOWNTO`/`STEP`/`ENDFOR`/`NEXT`, `WHILE`/`ENDWHILE`, `REPEAT`/`UNTIL`, `STOP`/`END`, `TRUE`/`FALSE`

**Stufe C:** `PROC`/`FUNC`, Wertparameter, `REF`, `CLOSED`, `IMPORT`, `RETURN`, Aufruf mit optionalem `EXEC`, Strukturprüfung vor `RUN`

**Stufe D:** `DIM` und Indexzugriff, Teilzeichenkette, `INPUT`, `DATA`/`READ`/`RESTORE`/`EOD`, `GOTO` und Marken

**Darüber hinaus schon da:** `SAVE` als Text (`.cml`) und binär (`.ccml`, Text bleibt die Arbeitsdarstellung), `DEL`, `RENUM`, `AUTO`, `SCAN`, `CON`; `TRAP ESC` und Abbruch von `RUN` mit Strg+C; `LIST` mit Bereich, Prozedurname und Datei; `CASE`/`WHEN`/`OTHERWISE`; `ZONE`, `TAB`, `PRINT USING`; mehrere Anweisungen je Zeile mit `;`; Dateien `OPEN`/`CLOSE` mit `READ`, `WRITE`, `APPEND`, `RANDOM`, `READ FILE`/`WRITE FILE`, `PRINT FILE`/`INPUT FILE`, `EOF`; `TRAP`/`HANDLER`/`RETRY`/`ERRTEXT$`/`ERRLINE`; eingebaute Funktionen `ABS`, `SGN`, `INT`, `SQR`, `LEN`, `VAL`, `STR$`, `CHR$`, `ORD`, `RND`, `EXP`, `LOG`, `SIN`, `COS`, `TAN`, `ATN`, `EOF`

## Noch offen

Priorität und Reihenfolge sind bewusst lose; Details und aktuelle Grenzen stehen in [doc/benutzer.md](doc/benutzer.md) Abschnitt 10.

### 1. Formate und Editor

- Eigene Editorzeile mit History (Standardeingabe genügt vorerst)

### 2. OpenComal und C64-Extras (nicht Kernziel)

Nur wenn gewünscht, nicht Voraussetzung für den PC-Meilenstein: `EXTERNAL`, `NAME`, `ENV`, `:+`/`:-`, Kurzschluss `AND THEN`, Grafik/Sprites/Sound.

### 3. Richtung 6502

Die tokenisierte Speicherablage und die Pages (0–127) sind die Zielmaschine für die W6502SBC, kein Teil des aktuellen Go-Interpreters. Tokenarten und Sprachmodell sollen übertragbar bleiben; die Seitenaufteilung selbst kommt später.

## Bewusst nicht jetzt

- `PEEK`, `POKE`, `SYS`: der PC meldet, dass der Befehl auf dieser Hardwareplattform nicht unterstützt wird
- Apostroph in Namen (`set'color`): ein Name ist Buchstabe, danach Buchstaben und Ziffern, optional `$` oder `#` am Ende
- Abbildung auf 6502-Pages und tokenisierte Ablage
- voller OpenComal-Umfang aus `doc/opencomal.md`
- C64-Grafik, Sprites, Sound
- mehrere Programme gleichzeitig im Speicher
- externe Prozeduren (`EXTERNAL`)

## Tests

Jede Erweiterung bekommt Tests ohne REPL: Parser/Runtime plus möglichst ein kleines Programm unter `examples/` bzw. einen String-`RUN` gegen erwartete Ausgabe. Die bestehenden Tests bleiben grün und werden bei Token- oder AST-Änderungen mitgezogen.
