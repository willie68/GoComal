# Plan: GoComal

Bezug für den Sprachkern: [COMAL im C64-Wiki](https://www.c64-wiki.de/wiki/Comal), Abschnitt Sprachkern (COMAL-80), nicht die C64-Grafik-, Sprite- und Sound-Erweiterungen. Die OpenComal-Erweiterungen aus `doc/opencomal.md` sind eine eigene Bahn, beschrieben unter [OpenComal-Kompatibilität](#opencomal-kompatibilität).

Handbücher: [doc/benutzer.md](doc/benutzer.md), [doc/manual.md](doc/manual.md). Überblick: [README.md](README.md).

## Ist-Zustand

Der PC-Interpreter unterstützt Direktmodus und nummerierte Programme. Einstieg, Paketaufteilung und CI stehen in der [README](README.md). Der [OpenComal-Abgleich](doc/opencomal-abgleich.md) dokumentiert den Sprachumfang und die bewussten Abweichungen.

### Entscheidungen zur Implementierung

- Quelltext bleibt die Grundlage für Bearbeitung und Speicherung. Der Programmspeicher hält die Token einer Zeile für weitere Aufrufe bereit. `SCAN` und `RUN` erhalten eigene Syntaxbäume, weil die Strukturprüfung Sprungziele einträgt.
- `LOAD` und `ENTER` prüfen vor dem Ersetzen oder Einfügen die Syntax aller Zeilen. Erst `SCAN` und `RUN` verlangen geschlossene Blöcke.
- Hauptprogramm, Routinen und Fortsetzungen behandeln Fehler und Unterbrechungen gemeinsam. Einfache Anweisungen nutzen auch im Direktmodus denselben Ausführungspfad.
- Sequenzielle Datendateien werden zeilenweise gelesen, `RANDOM` greift direkt auf den betreffenden Satz zu.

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

### 2. Richtung 6502

Die tokenisierte Speicherablage und die Pages (0–127) sind die Zielmaschine für die W6502SBC, kein Teil des aktuellen Go-Interpreters. Tokenarten und Sprachmodell sollen übertragbar bleiben; die Seitenaufteilung selbst kommt später.

## OpenComal-Kompatibilität

Ziel: ein Programm, das nach `doc/opencomal.md` geschrieben ist, lässt sich als Text laden und mit `RUN` ausführen. Der Speicher bleibt Text. `.ccml` ist das eigene Binärformat von GoComal. Das Binärformat von OpenComal ist implementationsabhängig und wird nicht gelesen. Die C-Schnittstelle für Erweiterungen (`SYS`, eigene PROC/FUNC in C) gehört nicht dazu.

Die Schritte bauen aufeinander auf. Jeder bekommt Tests ohne REPL und möglichst ein kurzes Programm unter `examples/`.

### 1. Abgleich

Erledigt. Die Liste aus Kapitel 6 steht in [doc/opencomal-abgleich.md](doc/opencomal-abgleich.md): schon da, fehlt, gewollt anders, abgelehnt. Der feste Programmsatz liegt unter `examples/opencomal/` und läuft in `TestOpenComalSuite`. Die Abweichungen stehen dort als gewollt, nicht als Lücke.

### 2. Ausdrücke und Zuweisung

Erledigt. `:+`, `:-`, `AND THEN`, `OR THEN`, `EOR`, `LN`, `ACS`, `ASN`, `DEG`, `RAD`, `FRAC`, `ROUND`, `PI`, `ERR` und `SPC$` sind beschrieben in [doc/benutzer.md](doc/benutzer.md). Eine Zuweisung ohne Index füllt ein Feld. `INPUT` schreibt einen Wert in jedes Element, `READ` aus `DATA` liest einen Wert je Feldplatz. `examples/opencomal/assign.cml` gehört zum Programmsatz. `ERR` ist 0 oder 1, keine OpenComal-Fehlernummer.

### 3. Schleifen und leere Anweisungen

Erledigt. `LOOP`/`ENDLOOP`, `EXIT`, `EXIT WHEN`, `EXIT IF` und `NULL` sind in [doc/benutzer.md](doc/benutzer.md) beschrieben. `EXIT` verlässt nur die nächste `LOOP`. Am Prompt beendet `EXIT` weiterhin GoComal. `examples/opencomal/loop.cml` gehört zum Programmsatz.

### 4. Prozeduren

Erledigt. `LOCAL` legt Skalare und Felder in der aktuellen Prozedur an, auch wenn sie offen ist. `NAME` rechnet den Ausdruck bei jedem Lesen im Aufrufer neu; eine Zuweisung daran ist ein Fehler. `PROC` und `FUNC` als Parameter verdecken eine gleichnamige Routine. `IMPORT umgebung: name` und `GLOBAL` holen eine vorhandene Variable; `_program` ist das Hauptprogramm. `STATIC` und `DYNAMIC` stehen nur vor `EXTERNAL`. Beschrieben in [doc/benutzer.md](doc/benutzer.md). `examples/opencomal/params.cml` gehört zum Programmsatz.

### 5. Dateien, Verzeichnisse, Programme zusammenführen

Erledigt. `SELECT OUTPUT` und `SELECT INPUT` lenken Ausgabe und Eingabe auf eine Datei; ein leerer Name stellt Bildschirm und Tastatur wieder her. `DELETE` löscht Zeilen wie `DEL` und, mit einer Zeichenkette, eine Datei. `DIR` listet Namen, `DIR$` den Pfad, `UNIT`/`UNIT$` das Laufwerk, `OS` und `PASS` einen Systembefehl. `CHDIR`, `MKDIR` und `RMDIR` ändern das Arbeitsverzeichnis. `LOAD` und `SAVE` ohne Namen verwenden den letzten Dateinamen. `ENTER` fügt Programmzeilen ein, `LOAD` ersetzt das Programm. Beschrieben in [doc/benutzer.md](doc/benutzer.md). `examples/opencomal/select.cml` gehört zum Programmsatz.

### 6. Module und mehrere Programme

Erledigt. `EXTERNAL` lädt beim Aufruf genau eine Routine aus einer Text- oder `.ccml`-Datei und prüft sie. Eine konstante Zeichenkette und `STATIC` bleiben für den Lauf geladen, `DYNAMIC` liest jedes Mal neu. `ENV` hält mehrere Programme; `MAIN` ist das erste, und die Kommandos gelten für das aktuelle. Beschrieben in [doc/benutzer.md](doc/benutzer.md). `examples/opencomal/external.cml` gehört zum Programmsatz.

### 7. Bedienung

Erledigt. `QUIT` beendet die REPL wie `EXIT` am Prompt. `RENUMBER` nummeriert wie `RENUM`. `EDIT` bietet einen Zeilenbereich an; eine leere Eingabe lässt die Zeile stehen. `TRACE on` schreibt die Quellzeile vor der Ausführung, `TRACE off` schaltet das aus. `PAGE` löscht den Bildschirm, `CURSOR spalte, zeile` setzt die Schreibmarke ab 0. `#` ist `FILE`. Strg+C bricht `INPUT` und `LIST` auf dem Bildschirm ab. Beschrieben in [doc/benutzer.md](doc/benutzer.md). `examples/opencomal/screen.cml` gehört zum Programmsatz.

### 8. Ergänzungen zum OpenComal-Abgleich

Erledigt. `RUN` mit Dateiausdruck lädt und prüft das Ziel vor dem Programmwechsel, am Prompt und im Programm. `LIST` und `SAVE` behandeln `EXTERNAL` als einzelne Zeile. `RANDOM` versteht `READ ONLY` und `READONLY`. `examples/opencomal/compat.cml` prüft den Vorrang der Potenz vor dem Vorzeichen, Teilzeichenketten von Feldelementen und indizierte `FOR`-Zähler.

## Bewusst nicht jetzt

- `PEEK`, `POKE`, `SYS`: der PC meldet, dass der Befehl auf dieser Hardwareplattform nicht unterstützt wird. Das gilt auch für die OpenComal-Bahn
- Apostroph in Namen (`set'color`): ein Name ist Buchstabe, danach Buchstaben und Ziffern, optional `$` oder `#` am Ende
- Binärdateien anderer OpenComal-Implementierungen
- C-Erweiterungen und `SYS` als Einsprung in systemabhängigen Code
- Abbildung auf 6502-Pages und tokenisierte Ablage
- C64-Grafik, Sprites, Sound

## Tests

Jede Erweiterung bekommt Tests ohne REPL: Parser/Runtime plus möglichst ein kleines Programm unter `examples/` bzw. einen String-`RUN` gegen erwartete Ausgabe. Die bestehenden Tests bleiben grün und werden bei Token- oder AST-Änderungen mitgezogen.
