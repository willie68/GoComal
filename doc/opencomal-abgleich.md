# OpenComal-Abgleich

Quelle ist Kapitel 6 von [opencomal.md](opencomal.md). Ein Eintrag ist **da**, **fehlt**, **anders** oder **abgelehnt**.

**da** heißt: ein Programm, das diese Form benutzt, läuft. **fehlt** nennt den Schritt im [Plan](../plan.md), der die Form nachliefert. **anders** ist umgesetzt und bleibt so. **abgelehnt** wird nicht nachgebaut.

Der feste Programmsatz liegt unter `examples/opencomal/` und läuft in `TestOpenComalSuite`. Dazu bleiben die Programme aus [benutzer.md](benutzer.md) Abschnitt 9 grün, insbesondere `examples/file.cml` und `examples/files.cml` für Dateien. Nach jedem weiteren Schritt muss dieser Satz weiter durchlaufen.

## Gewollt anders

| Thema | Verhalten in GoComal |
| --- | --- |
| Ganzzahlen | −32768 bis 32767, auch wenn OpenComal den Bereich dem C-Compiler überlässt |
| `ERR` | 0 vor dem ersten gefangenen Fehler, danach 1. OpenComal liefert eine Fehlernummer |
| Zeichenkette ohne `DIM` | höchstens 40 Zeichen. `DIM s$ OF n` setzt eine andere Grenze |
| `PRINT` | `;` setzt ein Leerzeichen, `,` springt zur nächsten `ZONE`. OpenComal druckt beide ohne Abstand |
| `LIST` | zeigt den eingegebenen Text, auch `EXEC` und Kommentare. OpenComal lässt `EXEC` im Listing weg |
| `EXIT` | Am Prompt beendet es die REPL. Im Programm verlässt es die nächste `LOOP` |
| `RANDOM`-Sätze | eigenes Textformat. Die Satzlänge einer anderen OpenComal-Implementierung gilt nicht |
| Namen | kein Apostroph. Ein Name beginnt mit Buchstabe oder Unterstrich, danach Buchstaben, Ziffern und Unterstriche, optional `$` oder `#`. `_program` ist das Hauptprogramm |

## Abgelehnt

| Thema | Grund |
| --- | --- |
| `SYS` (6.72) | meldet, dass der Befehl auf dieser Hardwareplattform nicht unterstützt wird |
| `PEEK`, `POKE` | dasselbe. In Kapitel 6 nicht als Schlüsselwort geführt |
| Binärdateien anderer OpenComal-Implementierungen | `.ccml` ist das eigene Format. Der Speicher bleibt Text |
| C-Erweiterungen | keine `PROC`/`FUNC` in C, kein `SYS` als Einsprung |
| Grafik, Sprites, Sound | nicht Teil des PC-Kerns |
| Seitenweise `LIST` | OpenComal hält auf Linux nach einem Bildschirm an. Die REPL hier nicht |
| `KEY$`, `INKEY$` | in `opencomal.md` nur angekündigt, nicht in Kapitel 6 beschrieben |

## Kapitel 6

| Abschnitt | Begriff | Stand |
| --- | --- | --- |
| 6.1 | `+` `−` `*` `/` `^` `DIV` `MOD` `AND` `OR` `IN` Vergleiche | da. Potenzen binden vor dem Vorzeichen: `-2^2` ergibt −4 |
| 6.1 | `EOR`, `AND THEN`, `OR THEN` | da. `EOR` steht auf derselben Stufe wie `OR` |
| 6.2 | `:=` und `=` | da |
| 6.2 | `:+` und `:-` | da. `:+` hängt bei Zeichenketten an, `:-` gilt nur für Zahlen |
| 6.2 | mehrere Anweisungen mit `;` | da |
| 6.2 | Teilzeichenkette links und rechts | da, auch bei Feldelementen wie `a$(1)(1:2)` |
| 6.2 | Zuweisung an ein ganzes Feld | da. `:=` schreibt denselben Wert in jedes Element |
| 6.3 | `ABS` `ATN` `COS` `EXP` `INT` `LOG` `NOT` `RND` `SGN` `SIN` `SQR` `TAN` | da. `LOG` ist der Zehnerlogarithmus. `RND`, `RND(x)` und `RND(x,y)` schließen die Grenzen ein |
| 6.3 | `VAL` `ORD` `LEN` `CHR$` `STR$` | da |
| 6.3 | `EOD` `ERRLINE` `FALSE` `TRUE` `ERRTEXT$` `EOF` | da |
| 6.3 | `ACS` `ASN` `DEG` `FRAC` `LN` `RAD` `ROUND` `PI` `ERR` | da. `ERR` ist 0 oder 1, siehe oben |
| 6.4 | `APPEND` | da |
| 6.5 | `AUTO` | da |
| 6.6 | `CASE` | da |
| 6.7 | `CLOSE` | da |
| 6.8 | `CLOSED` | da |
| 6.9 | `CON` | da |
| 6.10 | `CURSOR` | da. Spalte und Zeile ab 0, als ANSI-Folge |
| 6.11 | `DATA` | da |
| 6.12 | `DELETE` | da. Für Zeilen dasselbe wie `DEL`, mit Zeichenkette löscht es eine Datei |
| 6.13 | `DEL` | da, Zeilen und Dateien |
| 6.14 | `DIM`, untere Grenze, `OF` | da |
| 6.14a | `DIR` `DIR$` | da. `DIR` listet Namen, einen je Zeile, sortiert |
| 6.15 | `DO` | da, darf entfallen |
| 6.16 | `DOWNTO` | da |
| 6.17 | `DYNAMIC` | da. `EXTERNAL` wird bei jedem Aufruf neu geladen |
| 6.18 | `EDIT` | da. Bereich wie `DEL`. Eine leere Eingabe lässt die Zeile stehen |
| 6.19 | `ELIF` | da |
| 6.20 | `ELSE` | da |
| 6.21 | `END` | da |
| 6.22 | `ENDCASE` | da |
| 6.23 | `ENDFOR` | da |
| 6.24 | `NEXT` | da |
| 6.25 | `ENDFUNC` | da |
| 6.26 | `ENDIF` | da |
| 6.27 | `ENDLOOP` | da |
| 6.28 | `ENDPROC` | da |
| 6.29 | `ENDTRAP` | da |
| 6.30 | `ENTER` | da. Fügt Programmzeilen ein. `LOAD` ersetzt das Programm |
| 6.31 | `ENDWHILE` | da |
| 6.31a | `ENV` | da. `MAIN` ist die erste Umgebung. Ohne Namen listet `ENV`, der Stern markiert die aktuelle |
| 6.32 | `EXEC` | da |
| 6.33 | `EXIT` | da im Programm, auch `EXIT WHEN` und `EXIT IF`. Am Prompt beendet `EXIT` die REPL |
| 6.34 | `EXTERNAL` | da. Eine Routine je Datei, kein `DATA`. Konstante bleibt geladen, `DYNAMIC` liest neu |
| 6.35 | `FILE` | da |
| 6.36 | `FOR` kurz und lang, `STEP` | da, auch mit indiziertem Zähler, `DOWNTO`, `NEXT` und `ENDFOR` |
| 6.37 | `FUNC` | da |
| 6.38 | `IMPORT` ohne Umgebungsnamen, auch Felder mit `()` | da |
| 6.38 | `IMPORT name:` | da. `_program` ist das Hauptprogramm |
| 6.39 | `GLOBAL` | da, dasselbe wie `IMPORT` |
| 6.40 | `HANDLER` | da |
| 6.41 | `IF` kurz und lang, `THEN` darf entfallen | da |
| 6.42 | `INPUT` mit Prompt, `INPUT FILE` | da |
| 6.42 | ein Wert auf jedes Element eines Feldes | da, auch bei `INPUT FILE` |
| 6.43 | `LIST` mit Bereich, Name und Datei | da. `EXTERNAL` belegt eine Zeile und öffnet keinen Block |
| 6.44 | `LOCAL` | da, auch Skalare und in einer offenen Prozedur |
| 6.45 | `LOAD` mit Namen | da |
| 6.45 | `LOAD` ohne Namen | da, letzter Name von `LOAD`, `SAVE` oder `RUN` |
| 6.46 | `LOOP`, `EXIT`, `EXIT WHEN` | da |
| 6.47 | `NAME` | da. Jedes Lesen rechnet den Ausdruck im Aufrufer neu. Zuweisung ist ein Fehler |
| 6.48 | `NEW` | da |
| 6.49 | `NULL` | da |
| 6.50 | `OF` | da, darf bei `CASE` entfallen |
| 6.51 | `OPEN` mit `READ`, `WRITE`, `APPEND`, `RANDOM` | da. Bei `RANDOM` gelten `READ ONLY` und `READONLY` |
| 6.52 | `OS`, `PASS` | da. Eine leere Zeichenkette öffnet keine Shell |
| 6.53 | `OTHERWISE` | da |
| 6.54 | `PAGE` | da. Löscht den Bildschirm mit einer ANSI-Folge |
| 6.55 | `PRINT`, `PRINT FILE`, `PRINT USING` | da, mit der `PRINT`-Abweichung oben |
| 6.56 | `PROC` mit Wert, `REF` und Feld | da |
| 6.56 | `PROC`/`FUNC` als Parameter | da. Der Parameter verdeckt eine gleichnamige Routine |
| 6.56 | `EXTERNAL` | da. Die Parameterliste der Vorlage muss zur Datei passen, die Namen nicht |
| 6.57 | `QUIT` | da. Beendet die REPL wie `EXIT` am Prompt |
| 6.58 | `RANDOM` | da |
| 6.59 | `READ` einzelner Werte, `RESTORE` mit Marke | da |
| 6.59 | `READ` eines ganzen Feldes aus `DATA` | da. Der letzte Index läuft zuerst |
| 6.59 | `READ FILE` eines ganzen Feldes | da |
| 6.61 | `REF` | da |
| 6.62 | `RENUMBER` | da, dasselbe wie `RENUM` |
| 6.63 | `RENUM` | da |
| 6.64 | `REPEAT` | da |
| 6.65 | `RESTORE` | da |
| 6.65a | `RETRY` | da |
| 6.66 | `RETURN` | da |
| 6.67 | `RUN` | da. Ohne Argument am Prompt, mit Zeichenkettenausdruck auch im Programm. Das Ziel wird vor dem Wechsel geprüft |
| 6.68 | `SAVE` mit Namen, Text und `.ccml` | da |
| 6.68 | `SAVE` ohne Namen | da, letzter Name von `LOAD`, `SAVE` oder `RUN` |
| 6.69 | `SELECT OUTPUT` | da. Leerer Name stellt den Bildschirm wieder her. Bestehende Datei wird fortgeschrieben |
| 6.70 | `SELECT INPUT` | da. Leerer Name stellt die Tastatur wieder her |
| 6.71 | `SCAN` | da |
| 6.71a | `STATIC` | da. Die Routine bleibt nach dem ersten Aufruf für diesen Lauf geladen |
| 6.72 | `SYS` | abgelehnt |
| 6.74 | `STEP` | da |
| 6.74a | `SPC$` | da. 0 bis 32767 Leerzeichen |
| 6.75 | `STOP`, auch mit Text | da. `TRAP` fängt `STOP` nicht |
| 6.76 | `THEN` | da |
| 6.77 | `TO` | da |
| 6.78 | `TRACE` | da. `TRACE on` schreibt die Quellzeile vor der Ausführung |
| 6.79 | `TRAP`/`HANDLER`/`ENDTRAP`, `TRAP ESC` | da |
| 6.79 | Strg+C während `INPUT` und `LIST` | da. `TRAP ESC-` gilt auch für `INPUT`. `LIST` auf dem Bildschirm endet mit `STOP` |
| 6.79a | `UNIT`, `UNIT$` | da. Unter Windows wechselt `UNIT` das Laufwerk. Sonst merkt sich `UNIT` den Namen, und `UNIT$` ist sonst `C:` |
| 6.80 | `UNTIL` | da |
| 6.81 | `USING` | da |
| 6.82 | `WHEN` | da |
| 6.83 | `WHILE` | da |
| 6.84 | `WRITE`, auch ganze Felder | da |
| 6.85 | Marke `name:` | da, für `GOTO` und `RESTORE` |
| 6.86 | Prozeduraufruf, `EXEC` darf stehen | da |

`#` als Kurzform für `FILE` steht in Abschnitt 5.3, nicht in Kapitel 6. Es ist umgesetzt: `#` ist dasselbe Token wie `FILE`.

`CHDIR`, `MKDIR` und `RMDIR` beschreibt Kapitel 6 nicht. Sie sind umgesetzt: `CHDIR` wechselt das Arbeitsverzeichnis, `MKDIR` legt eines an, `RMDIR` entfernt ein leeres Verzeichnis.

## Programmsatz

| Datei | Deckt ab |
| --- | --- |
| `examples/opencomal/expr.cml` | Zuweisung, `DIV`, `MOD`, `IN`, `NOT`, `AND`, `OR`, die vorhandenen Funktionen, Grenze 32767, 40 Zeichen, `;` |
| `examples/opencomal/structure.cml` | `IF`/`ELIF`, `FOR`/`DOWNTO`, `WHILE`, `REPEAT`, `CASE` |
| `examples/opencomal/compat.cml` | Potenzen und Vorzeichen, Teilzeichenketten von Feldelementen, indizierte `FOR`-Zähler |
| `examples/opencomal/routine.cml` | `PROC`, `FUNC`, `REF`, `CLOSED`, `IMPORT`, Feldparameter |
| `examples/opencomal/array.cml` | `DIM` mit unterer Grenze und `OF`, Teilzeichenkette, `DATA`, `RESTORE`, `EOD` |
| `examples/opencomal/trap.cml` | `TRAP`, `ERRTEXT$`, `ERRLINE` |
| `examples/opencomal/input.cml` | `INPUT` mit Prompt |
| `examples/opencomal/print.cml` | `PRINT`, `ZONE`, `TAB`, `PRINT USING` |
| `examples/opencomal/assign.cml` | `:+`, `:-`, `EOR`, `AND THEN`, `OR THEN`, die neuen Funktionen, Feld und `READ` |
| `examples/opencomal/loop.cml` | `LOOP`, `EXIT`, `EXIT WHEN`, `NULL` |
| `examples/opencomal/params.cml` | `LOCAL`, `NAME`, `PROC` als Parameter, `IMPORT _program:` |
| `examples/opencomal/select.cml` | `SELECT OUTPUT`, `SELECT INPUT`, `DELETE` |
| `examples/opencomal/external.cml` | `EXTERNAL`, dazu `mod.cml` |
| `examples/opencomal/screen.cml` | `PAGE`, `CURSOR`, `TRACE` |

`TestOpenComalSuite` prüft außerdem, dass `PEEK`, `POKE` und `SYS` die Hardwaremeldung bringen und dass ein Apostroph im Namen kein Programm ergibt.
