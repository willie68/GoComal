# Plan: GoComal bis zum ersten lauffähigen Terminal

Bezug für den Sprachumfang: [COMAL im C64-Wiki](https://www.c64-wiki.de/wiki/Comal), Abschnitt Sprachkern (COMAL-80), nicht die C64-Grafik-, Sprite- und Sound-Erweiterungen und nicht der volle OpenComal-Umfang aus `doc/opencomal.md`.

Erstes Ziel: ein Terminal, in dem ein COMAL-Programm als Textdatei geladen und ausgeführt wird.

```
LOAD "examples/hello.cml"
RUN
```

## Ist-Zustand

Vorhanden sind eine REPL in `cmd/main.go` und ein Tokenizer in `internal/tokenizer`.

Die REPL gibt ein Banner aus, liest Zeilen und tokenisiert sie. Ausgewertet wird nur das erste Token `EXIT`, das den Prozess beendet. `autoNumber` wird gesetzt und nie benutzt. Es gibt keinen Programmspeicher, keinen Parser und keinen Interpreter.

Der Tokenizer teilt eine Zeile an Leerzeichen, erkennt Schlüsselwörter (Groß/Klein), eine Zeilennummer am Zeilenanfang, Ganzzahlen, Gleitkommazahlen und den Platzhalter `NNG` für ein ausgelassenes Argument nach einem Komma. Alles andere bleibt ein String, inklusive der Anführungszeichen.

Damit lassen sich die vorhandenen Tests bestehen (`load "test.sym"`, `exit -1`). Echte COMAL-Zeilen scheitern, weil Operatoren, Strings und Kommentare nicht vom umgebenden Text getrennt werden:

- `10 a:=1` wird nicht in Name, `:=` und Zahl zerlegt
- `PRINT "Hallo Welt"` bricht am Leerzeichen im String
- `// kommentar`, `<=`, `<>`, Klammern und `;` kleben an Nachbartoken
- In der Schlüsselwortliste steht `MEW` statt `NEW`, dadurch stimmt die Konstante `NEW` nicht mit dem Text `NEW` überein

Die Speicherseiten-Skizze in der README (Page 0 bis 127, tokenisierte Ablage für den 6502) ist die spätere Zielmaschine. Für den PC-Interpreter sind normale Go-Strukturen der richtige Zwischenschritt. Die Tokenarten sollen zum COMAL-Kern passen, damit sich das Sprachmodell später übertragen lässt. Die Seitenaufteilung selbst ist kein Teil dieses Ziels.

## Zielbild des ersten Meilensteins

Ein Programm liegt als Text mit Zeilennummern vor, zum Beispiel:

```
0010 // Hallo
0020 name$:="Welt"
0030 PRINT "Hallo, ";name$
0040 FOR i#:=1 TO 3 DO
0050   PRINT i#
0060 ENDFOR
```

Die REPL unterscheidet zwei Arten von Eingabe, wie in der README skizziert:

- Zeile beginnt mit einer Zahl von 1 bis 9999: die Zeile wird im Programmspeicher abgelegt oder eine bestehende Zeile ersetzt. Eine Zeile, die nur aus der Nummer besteht, löscht diese Zeile.
- Zeile beginnt mit einem Kommando oder einer Anweisung: sie wird sofort ausgeführt (Direktmodus).

Für diesen Meilenstein liest `LOAD` eine Textdatei mit nummerierten Zeilen und ersetzt das Programm im Speicher. Auf dem C64 ist `LOAD` das Binärformat und `ENTER` der Textimport. Ein Binärformat gibt es hier noch nicht, deshalb übernimmt `LOAD` vorerst die Rolle von `ENTER`. `SAVE` kann später dieselbe Textdarstellung schreiben.

`RUN` führt das Programm im Speicher von der kleinsten Zeilennummer an aus. `LIST` zeigt es an, `NEW` löscht es. `EXIT` beendet die REPL (PC-Erweiterung; im COMAL-Kern heißt das Kommando `QUIT`).

Direktmodus für denselben Anweisungssatz ist derselbe Interpreter ohne Programmspeicher, also kein Extra-Pfad. Eine Zeile ohne Nummer wie `PRINT 2+3` soll funktionieren, sobald `PRINT` und Ausdrücke laufen.

## Sprachumfang in Stufen

Alles außerhalb der jeweiligen Stufe bleibt bewusst liegen, auch wenn das Schlüsselwort schon in der Tokenliste steht.

### Stufe A, nötig für LOAD und ein erstes RUN

- Kommentare mit `//` bis Zeilenende
- Zahlen: Ganzzahl, Dezimalpunkt, optional `E`-Exponent. Negatives Vorzeichen ist ein unärer Operator, kein Teil des Literals
- Zeichenketten in doppelten Anführungszeichen
- Namen: Buchstabe, danach Buchstaben und Ziffern. `$` für Zeichenketten, `#` für Ganzzahl, sonst Gleitkomma. Apostroph im Namen (`set'color`) erst, wenn Prozeduren drankommen
- Operatoren: `+ - * / ^` (und `↑` als Alias für Potenz), `DIV`, `MOD`, Vergleiche `< <= = >= > <>`, `IN`, `NOT`, `AND`, `OR`
- Vorrang wie im Wiki: Potenz, dann `* / DIV MOD`, dann `+ -`, dann Vergleiche und `IN`, dann `NOT`, `AND`, `OR`. `AND`/`OR`/`NOT` sind logisch und liefern 0 oder 1, keine Bitoperationen
- Zuweisung `:=`. Ein einzelnes `=` in einer Zuweisung darf als Erleichterung dasselbe bedeuten, in einem Vergleich bleibt es der Vergleich
- `PRINT` mit Ausdrücken, Trenner `;` und `,` zunächst gleich behandeln. Ein Trenner am Zeilenende unterdrückt den Zeilenumbruch
- Kommandos `LOAD`, `LIST`, `NEW`, `RUN`, `EXIT`

Damit läuft ein Programm aus Zuweisungen, Ausdrücken und Ausgabe.

### Stufe B, Steuerung

- `IF … THEN` einzeilig und mehrzeilig mit `ELSE`, `ELIF`, `ENDIF`
- `FOR` / `ENDFOR` mit `TO`, optional `STEP`. `DOWNTO` und das Synonym `NEXT` danach
- `WHILE` / `ENDWHILE` und `REPEAT` / `UNTIL`
- `STOP` zurück in die REPL, `END` beendet den Lauf ohne Fortsetzung

`TRUE` ist 1, `FALSE` ist 0. Jeder Wert ungleich 0 gilt in einer Bedingung als wahr.

### Stufe C, Prozeduren und Funktionen

- `PROC` / `ENDPROC`, `FUNC` / `ENDFUNC`, Aufruf über den Namen, `EXEC` als optionales Vorsatzwort
- Parameter als Wert. `REF` (Referenz) erst danach
- `CLOSED` mit eigenem Variablenraum, `IMPORT` danach
- `RETURN` mit Wert nur aus einer Funktion
- Prozeduren dürfen im Quelltext hinter ihrem Aufruf stehen. Vor `RUN` wird die Struktur einmal geprüft (offene `IF`/`FOR`/`PROC`, Funktion ohne `RETURN`)

### Stufe D, Daten und Eingabe

- `DIM` für Arrays (Untergrenze standardmäßig 1) und maximale Zeichenkettenlänge. Ohne `DIM` sind Zeichenketten auf 40 Zeichen begrenzt und werden bei Überlänge abgeschnitten
- `INPUT` von der Tastatur
- `DATA`, `READ`, `RESTORE`, `EOD`
- `GOTO` und benannte Marken `name:`

### Später, nicht Teil des ersten Ziels

Dateien (`OPEN`, `CLOSE`, `READ FILE`, `WRITE`, `APPEND`, `RANDOM`), `CASE`/`WHEN`/`OTHERWISE`, `PRINT USING`, `SELECT`, `ZONE`, `AUTO`, `DEL`, `RENUM`, `SCAN` als eigenes Kommando (die Strukturprüfung sitzt in `RUN`), eingebaute Funktionen über den kleinen Kern hinaus, `POKE`/`PEEK`/`SYS`, Grafik und der OpenComal-Zusatz (`EXTERNAL`, `NAME`, `TRAP`, `ENV`, `:+`, `:-`, Kurzschluss `AND THEN`).

Eingebaute Funktionen, sobald Ausdrücke ausgewertet werden, in dieser Reihenfolge: `ABS`, `SGN`, `INT`, `SQR`, `LEN`, `VAL`, `STR$`, `CHR$`, `ORD`, `RND`. Danach `EXP`, `LOG`, `SIN`, `COS`, `TAN`, `ATN`, `EOF`.

## Aufbau im Code

Vier Pakete unter `internal/`, die REPL bleibt dünn.

| Paket | Aufgabe |
| --- | --- |
| `tokenizer` | Eine Zeile in eine Tokenfolge. Jedes Token hat Art, Text und Spalte. Keine `[]any`-Mischung mehr aus Schlüsselwort, `int`, `float64` und String |
| `program` | Geordnete Zeilen (Nummer, Quelltext, Tokens). Einfügen, Löschen, `LIST`, Laden und später Speichern als Text |
| `parser` | Eine Tokenfolge wird zu einer Anweisung oder einem Ausdruck. Mehrzeilige Konstrukte bleiben einzelne Anweisungen; die Klammerung (`ENDIF` zu `IF`) macht der Lauf bzw. die Prüfung vor `RUN` |
| `runtime` | Werte (Ganzzahl, Gleitkomma, Zeichenkette, Feld), Variablenraum, Auswertung, Ausführung |

`cmd/main.go` liest nur noch die Zeile, ruft den Tokenizer und verteilt: Programmzeile in den Speicher, Kommando an die REPL, Anweisung an den Interpreter.

Fehler nennen Zeilennummer und eine kurze Meldung (`Syntaxfehler in 40`, `ENDIF fehlt`, `Variable nicht definiert`). Ein Abbruch mit Ctrl+C soll einen laufenden `RUN` in die REPL zurückbringen.

Zahlen: Ganzzahlvariablen (`#`) im Bereich −32768 bis 32767, wie auf dem C64. Gleitkomma als `float64`. Ausgabe von Gleitkomma so, dass `PRINT 1/2` lesbar ist und nicht eine lange Binärdarstellung zeigt.

## Reihenfolge der Arbeit

### 1. Tokenizer, der COMAL-Zeilen trägt

Der jetzige Schnitt an Leerzeichen wird ersetzt. Der Lexer liest Zeichen für Zeichen:

- Whitespace trennt, hat selbst keine Bedeutung (Einrückung in `LIST` kommt später aus der Struktur, nicht aus der Quelle)
- Zeichenketten und `//`-Kommentare vor allem anderen
- zweistellige Operatoren (`:=`, `<=`, `>=`, `<>`) vor den einstelligen
- Zahlen inklusive `.5` und `1E-2`
- Namen und Schlüsselwörter danach; ein bekanntes Wort wird zum Schlüsselwort-Token, sonst zum Namen. `$` und `#` gehören zum Namen
- Klammern, Komma, Semikolon, Doppelpunkt

Die Konstante `NEW` zeigt auf den Text `NEW`. `EXIT` bleibt die PC-Erweiterung.

Tests aus dem jetzigen Paket bleiben grün, dazu Fälle ohne erzwungene Leerzeichen: `10 a:=1`, `PRINT "Hallo Welt"`, `IF a<=b THEN PRINT a`, `10 PRINT 1 // x`.

### 2. Programmspeicher und Kommandos

- Map bzw. sortierte Liste von Zeilennummern 1 bis 9999 auf Quelltext
- Eingabe `10 PRINT 1` speichert, erneute Eingabe derselben Nummer ersetzt, `10` allein löscht
- `NEW` leert den Speicher
- `LIST` gibt die Zeilen aufsteigend aus
- `LOAD "datei"` liest Zeilen, ignoriert Leerzeilen, verlangt eine Zeilennummer am Anfang jeder übrigen Zeile, ersetzt das Programm. Pfad relativ zum Arbeitsverzeichnis. Die Anführungszeichen sind optional, damit `LOAD examples/hello.cml` im Terminal bequem ist
- `RUN` ohne Programm meldet das und tut nichts weiter
- `examples/` mit zwei kurzen Dateien, an denen man `LOAD` und `RUN` sieht

Direkt eingegebene Anweisungen laufen denselben Weg wie Programmzeilen, nur ohne Ablage.

### 3. Ausdrücke und PRINT

Parser für Ausdrücke mit dem Vorrang von oben, plus unäres `+`, `-` und `NOT`.

Werte und ein globaler Variablenraum. Lesen einer unbekannten Variable ist ein Fehler (COMAL legt nicht stillschweigend 0 an, sobald die Strukturprüfung Namen kennt; bis dahin reicht der Fehler zur Laufzeit).

Zuweisung prüft die Art: einer `#`-Variable nur Ganzzahlen im C64-Bereich, einer `$`-Variable nur Zeichenketten, sonst Gleitkomma. Zuweisung an die falsche Art ist ein Fehler.

`PRINT` schreibt in die Standardausgabe.

Ab hier erfüllt `LOAD` plus `RUN` das Ziel für Programme aus Rechnung und Ausgabe. Beispiel, das danach laufen soll:

```
0010 a:=2
0020 b:=a*3+1
0030 PRINT "Ergebnis = ";b
```

### 4. Steuerung

Vor `RUN` ein Durchlauf, der zu jedem `IF`, `FOR`, `WHILE`, `REPEAT` das schließende Wort sucht und die Ziele speichert. Ein Strukturfehler bricht `RUN` ab, bevor etwas ausgeführt wird.

Der Interpreter hält einen Befehlszeiger (Zeilennummer plus Position in der Zeile, damit später mehrere Anweisungen mit `;` möglich sind; in dieser Stufe eine Anweisung pro Zeile).

Schleifenzähler und Rücksprungziele liegen auf einem Stapel. `STOP` und ein Fehler verlassen den Lauf und lassen die REPL am Leben.

Beispiel danach:

```
0010 n#:=0
0020 WHILE n#<3 DO
0030   n#:=n#+1
0040   IF n#=2 THEN
0050     PRINT "zwei"
0060   ELSE
0070     PRINT n#
0080   ENDIF
0090 ENDWHILE
```

### 5. PROC, FUNC, DIM, INPUT, DATA

In dieser Reihenfolge, jeweils mit Tests am Parser und an einem kleinen Programm unter `examples/`:

1. `PROC` ohne Parameter, dann mit Wertparametern, dann `FUNC` und `RETURN`
2. `DIM` und Indexzugriff, Teilzeichenkette `s$(start:ende)`
3. `INPUT`
4. `DATA` / `READ` / `RESTORE`
5. `GOTO` und Marken

`REF`, `CLOSED` und `IMPORT` folgen, wenn Aufrufe und der Variablenraum stabil sind.

### 6. Aufräumen Richtung Sprachkern

`LIST` rückt `IF`, Schleifen und `PROC` ein und schreibt Schlüsselwörter groß, wie COMAL das beim Auflisten tut. `SAVE` schreibt die Textdatei, die `LOAD` wieder liest. `DEL` mit Bereich und `RENUM` kommen danach. `SCAN` ist die Strukturprüfung aus Stufe 4 ohne anschließenden Lauf.

## Tests

Jede Stufe bekommt Beispiele, die ohne die REPL laufen: Tokenizer- und Parser-Tests plus ein Test, der eine Programmquelle aus einem String lädt und die Ausgabe von `RUN` gegen einen erwarteten Text prüft. Die REPL selbst bleibt dafür unangetastet.

Die bestehenden Tokenizer-Tests werden auf die neuen Tokenarten umgestellt, nicht gelöscht. Der Fall mit `NNG` (ausgelassenes Argument) entfällt, bis `INPUT` oder `PRINT` das Komma wirklich als eigenen Trenner modelliert.

## Bewusst nicht jetzt

- Abbildung auf 6502-Pages und die tokenisierte Speicherablage aus der README
- OpenComal (`doc/opencomal.md`) über den COMAL-80-Kern hinaus
- C64-spezifische Befehle, auch wenn `PEEK`, `POKE` und `SYS` schon als Token existieren
- Binäres `SAVE`/`LOAD`, mehrere Programme im Speicher, externe Prozeduren
- Eine eigene Editorzeile mit History; die Standardeingabe genügt
