# GoComal

Die englische Fassung steht in [manual.md](manual.md).

GoComal ist ein COMAL-80-Interpreter für den PC. Der Sprachumfang folgt dem [COMAL-Kern im C64-Wiki](https://www.c64-wiki.de/wiki/Comal). Grafik, Sprites, Sound und der volle OpenComal-Umfang aus `doc/opencomal.md` gehören nicht dazu. Die Beschreibung der Sprachkonzepte folgt dem Aufbau von OpenComal ab Kapitel 5.

Programme sind Textdateien mit Zeilennummern. Die Beispiele liegen unter `examples/`.

## 1. Start

Go muss installiert sein. Im Projektverzeichnis:

```
scripts\build.cmd
scripts\start.cmd
```

`build.cmd` erzeugt `bin\gocomal.exe`. `start.cmd` baut neu und startet das Programm.

Nach dem Banner steht `READY>` und der Cursor ist ein Block. Ab der zweiten Eingabe lautet die Eingabeaufforderung nur noch `>`. Eine leere Eingabe tut nichts. Das Programmende der Eingabe (unter Windows Strg+Z, dann Enter) beendet GoComal genauso wie `EXIT` und `QUIT`. Strg+C bricht einen laufenden `RUN` ab, auch während `INPUT`, und ein `LIST` auf dem Bildschirm.

Eine Programmdatei kann beim Start mitgegeben werden. Sie wird geladen, die Eingabe bleibt offen. `-run` lädt die Datei, führt sie aus und beendet den Prozess, sobald das Programm durchgelaufen ist. `-check` lädt die Datei, prüft Syntax und Struktur wie `SCAN` und beendet den Prozess, ohne das Programm auszuführen. Bei Erfolg erscheint keine Meldung, der Rückgabewert ist 0. Banner und Version gibt es in beiden Modi nur mit `-v`. Fehler und die Ausgabe des Programms erscheinen immer.

```
gocomal examples\hello.cml
gocomal -run examples\hello.cml
gocomal -check examples\data.cml
```

Fehler erscheinen als `err: …`.

## 2. Programm

Jede `ENV`-Umgebung hat einen eigenen Programmspeicher. Beim Start ist `MAIN` aktiv. Die Zeilennummern bestimmen die Reihenfolge der Programmzeilen.

Eine Zeile, die mit einer Zahl von 1 bis 9999 beginnt, wird gespeichert. Dieselbe Nummer ersetzt die alte Zeile. Eine Zeile, die nur aus der Nummer besteht, löscht sie. Gespeichert wird nur, was der Parser annimmt.

```
> 10 PRINT "Hello"
> 20 name$:="World"
> 10
```

Alles andere wird sofort ausgeführt: Kommandos und einzelne Anweisungen.

```
> a:=2
> PRINT a*3+1
7
```

Mehrere einfache Anweisungen lassen sich mit `;` trennen. `//` leitet einen Kommentar bis zum Zeilenende ein. Innerhalb einer Zeichenkette bleibt `//` Text. `SAVE` und `LIST` behalten Kommentare.

Schlüsselwörter und Namen unterscheiden keine Groß- und Kleinschreibung. `LIST` schreibt Schlüsselwörter groß, rückt `IF`, Schleifen und `PROC`/`FUNC` um zwei Leerzeichen ein und lässt die Schreibweise der Namen so, wie sie eingegeben wurden. Die Zeilennummern erscheinen vierstellig.

Vor `RUN` und bei `SCAN` wird die Struktur geprüft. Offen oder kreuzweise verschachtelt heißt: es wird nichts ausgeführt. Mehrzeilige Blöcke brauchen einen passenden Abschluss: `IF` und `ENDIF`, `CASE` und `ENDCASE`, `FOR` und `ENDFOR` oder `NEXT`, `WHILE` und `ENDWHILE`, `REPEAT` und `UNTIL`, `LOOP` und `ENDLOOP`, `PROC` und `ENDPROC`, `FUNC` und `ENDFUNC`. Eine `EXTERNAL`-Deklaration steht für sich. `LIST name` zeigt dafür nur die Deklarationszeile. Dieselbe Prozedur oder Marke darf nur einmal vorkommen. `SCAN` meldet bei Erfolg nichts.

## 3. Variablen

Der letzte Buchstabe des Namens legt die Art fest.

| Name | Art | Grenzen |
| --- | --- | --- |
| `a`, `summe` | Gleitkomma | `float64` |
| `n#`, `i#` | Ganzzahl | −32768 bis 32767 |
| `s$`, `name$` | Zeichenkette | 40 Zeichen, danach abgeschnitten |

Namen beginnen mit einem Buchstaben oder einem Unterstrich. Danach sind Buchstaben, Ziffern und Unterstriche erlaubt. `_program` ist der Name des Hauptprogramms für `IMPORT`. Ein Apostroph mitten im Namen, wie `set'color`, gehört nicht dazu.

`DIM s$ OF 80` setzt die Höchstlänge. Eine längere Zuweisung wird abgeschnitten. `DIM` ohne Feldgrenzen gilt nur für Zeichenketten. Eine Zeichenkette ohne `DIM` ist auf 40 Zeichen begrenzt.

Eine Zuweisung an die falsche Art ist ein Fehler. `a#:=1/2` scheitert, weil das Ergebnis Gleitkomma ist. `a#:=INT(3.9)` ist erlaubt, weil `INT` eine Ganzzahl liefert. Eine unbekannte Variable zu lesen ist ein Fehler. GoComal legt sie nicht stillschweigend mit 0 an.

`RUN` löscht die Variablen des Direktmodus und lässt danach die Variablen des Laufs stehen. `NEW` löscht das Programm und lässt die Variablen stehen.

## 4. Ausdrücke und Operatoren

Zahlen sind Ganzzahlen, Dezimalzahlen und Exponentialschreibweise: `2`, `1.5`, `.5`, `1E-2`. Ein Minus davor ist ein Operator.

Zeichenketten stehen in doppelten Anführungszeichen. Ein Anführungszeichen im Text schreibt man doppelt: `"say ""hello"""`.

`TRUE` ist 1, `FALSE` ist 0. In einer Bedingung gilt jeder Wert ungleich 0 als wahr. `EOD` ist 1, wenn `READ` nichts mehr lesen kann, sonst 0.

Operatoren, von eng nach lose:

1. `^` und `↑`, rechts nach links: `2^3^2` ist 512
2. Vorzeichen `+`, `-`: `-2^2` ist −4, `(-2)^2` ist 4, `2^-2` ist 0,25
3. `*`, `/`, `DIV`, `MOD`
4. `+`, `-`. `+` hängt Zeichenketten aneinander
5. `<`, `<=`, `=`, `>=`, `>`, `<>` und `IN`
6. `NOT`
7. `AND` und `AND THEN`
8. `OR`, `OR THEN` und `EOR`

`AND`, `OR`, `EOR` und `NOT` sind logisch und liefern 0 oder 1. `EOR` ist wahr, wenn genau eine Seite wahr ist. `DIV` teilt ganzzahlig Richtung 0: `-7 DIV 2` ist −3. Der zweite Operand von `MOD` muss positiv sein. Division durch 0 ist ein Fehler.

`AND THEN` und `OR THEN` rechnen die rechte Seite nicht, wenn das Ergebnis schon feststeht. `0 AND THEN 1/0` ist 0. `1 OR THEN 1/0` ist 1. `AND` und `OR` ohne `THEN` rechnen immer beide Seiten.

`IN` sucht eine Zeichenkette in einer anderen und liefert die Position ab 1. Fehlt sie, ist das Ergebnis 0. `"" IN "abc"` ist 0.

## 5. Zuweisung

```
a := 2
name$ = "World"
```

`:=` ist die Zuweisung. Ein einzelnes `=` an dieser Stelle bedeutet dasselbe. In einem Ausdruck bleibt `=` der Vergleich. `:+` addiert den Wert zum bisherigen Inhalt, bei einer Zeichenkette hängt es an. `:-` zieht ab und gilt nur für Zahlen. Fehlt die Variable, ist `:+` und `:-` ein Fehler. `DO`, `THEN` und `OF` dürfen an den Stellen fehlen, an denen sie nur die Zeile lesbarer machen.

Steht links ein Feld ohne Index, schreibt `:=` denselben Wert in jedes Element. `:+` und `:-` gelten dann für jedes Element einzeln. `DIM` muss vorher stehen.

Mehrere Anweisungen stehen in einer Zeile und sind durch `;` getrennt.

```
a:=1; b:=2; PRINT a+b
```

Das Semikolon in `PRINT` bleibt der Abstand zwischen Werten. Eine weitere Anweisung beginnt, wenn nach `;` eine Zuweisung oder ein Schlüsselwort steht: `PRINT a; b:=1` druckt `a` und weist danach `b` zu. Eine Kurzform von `IF`, `FOR` oder `WHILE` umfasst nur die unmittelbar folgende Anweisung. Was hinter dem nächsten `;` steht, läuft danach und nicht im Rumpf. `FOR i#:=1 TO 3 DO s:=s+1; PRINT s` zählt dreimal und druckt `s` einmal. `ENDIF`, `ELSE`, `PROC` und die übrigen Anweisungen, die einen Block öffnen oder schließen, stehen allein auf der Zeile.

## 6. Eingebaute Funktionen

Allgemeine Form: `NAME(ausdruck)`. `RND` darf auch ohne Klammern stehen. Winkel für `SIN`, `COS`, `TAN` und `ATN` sind im Bogenmaß.

Zahl rein, Zahl raus:

| Funktion | Ergebnis |
| --- | --- |
| `ABS(x)` | Betrag. Die Art bleibt Ganzzahl oder Gleitkomma. |
| `SGN(x)` | −1, 0 oder 1 |
| `INT(x)` | Ganzzahlanteil Richtung 0. `INT(-3.7)` ist −3. |
| `SQR(x)` | Quadratwurzel. Eine negative Zahl ist ein Fehler. |
| `EXP(x)` | e hoch x |
| `LOG(x)` | Zehnerlogarithmus. Das Argument muss positiv sein. |
| `LN(x)` | Natürlicher Logarithmus. Das Argument muss positiv sein. |
| `SIN(x)`, `COS(x)`, `TAN(x)` | Sinus, Kosinus, Tangens |
| `ATN(x)` | Arkustangens |
| `ACS(x)`, `ASN(x)` | Arkuskosinus und Arkussinus. Das Argument muss zwischen −1 und 1 liegen. |
| `DEG(x)` | Grad aus dem Bogenmaß. `DEG(PI)` ist 180. |
| `RAD(x)` | Bogenmaß aus Grad. |
| `FRAC(x)` | Der Teil hinter `INT(x)`. `FRAC(-3.5)` ist −0.5. |
| `ROUND(x)` | Nächste Ganzzahl. Eine 5 hinter dem Komma rundet von 0 weg. `ROUND(2.5)` ist 3, `ROUND(-1.5)` ist −2. |
| `PI` | Die Kreiszahl, ohne Argument. |
| `RND` | Gleitkommazahl von 0 bis unter 1 |
| `RND(x)` | Ganzzahl von 0 bis x, beide Enden einschließlich |
| `RND(x,y)` | Ganzzahl von x bis y, beide Enden einschließlich |
| `EOF(n)` | 1, wenn bei Datei n nichts mehr zu lesen ist, sonst 0 |

Zeichenkette rein, Zahl raus:

| Funktion | Ergebnis |
| --- | --- |
| `LEN(s$)` | Anzahl der Zeichen |
| `VAL(s$)` | Die ganze Zeichenkette muss eine Zahl sein. Leerzeichen am Rand fallen weg. `VAL(" 12")` ist 12, `VAL("1.5")` ist 1.5. |
| `ORD(s$)` | Zeichencode des ersten Zeichens. Eine leere Zeichenkette ist ein Fehler. |

Zahl rein, Zeichenkette raus:

| Funktion | Ergebnis |
| --- | --- |
| `CHR$(n)` | Das Zeichen mit dem Code n. Erlaubt sind 0 bis 255. |
| `STR$(n)` | Dieselbe Schreibweise, die `PRINT` für die Zahl benutzt. `STR$(1/2)` ist `"0.5"`. |
| `SPC$(n)` | n Leerzeichen. Erlaubt sind 0 bis 32767. |

`ERRTEXT$`, `ERRLINE` und `ERR` haben kein Argument und gehören zum `TRAP`-Handler. `ERRTEXT$` ist der Text des letzten gefangenen Fehlers, `ERRLINE` seine Zeilennummer. `ERR` ist 0, solange noch kein Fehler gefangen wurde, und danach 1. OpenComal unterscheidet Fehlernummern; GoComal tut das nicht. Vor dem ersten Fehler sind der Text leer und die Nummern 0.

## 7. Anweisungen

### PRINT

`PRINT` schreibt die Werte. Ein Semikolon zwischen zwei Werten setzt ein Leerzeichen. Ein Komma springt an den Anfang der nächsten Druckzone. `ZONE 0` ist die Voreinstellung: das Komma setzt dann nichts dazwischen. `ZONE n` setzt die Breite, `ZONE 5` lässt `PRINT "A","B","C"` als `A    B    C` erscheinen. Eine negative Breite ist ein Fehler. `NEW` setzt die Zone auf 0 zurück.

`TAB(n)` setzt die nächste Ausgabe auf Spalte n. Die erste Spalte ist 1, erlaubt sind 1 bis 255. Liegt die Spalte schon hinter der aktuellen Position, bleibt die Position. Hinter `TAB` steht ein Komma, damit die Zone 0 kein weiteres Leerzeichen einfügt: `PRINT TAB(5),"*"`.

Ein Trenner am Ende unterdrückt den Zeilenumbruch. `PRINT` ohne Ausdruck schreibt eine Leerzeile. Gleitkomma erscheint in kurzer Form, `PRINT 1/2` ergibt `0.5`.

`PRINT USING` füllt eine Vorlage. `#` ist eine Ziffernstelle, `.` der Dezimalpunkt und braucht auf beiden Seiten mindestens ein `#`. Ein Minus direkt vor dem Feld ist das Vorzeichen und rückt an die Ziffern heran. Führende Nullen werden Leerzeichen, Nachkommastellen bleiben stehen. Passt der ganzzahlige Teil nicht ins Feld, steht dort für jede Stelle des Feldes ein `#`.

```
PRINT USING "TOTAL $###.##": 25.6
PRINT USING "##": -3
PRINT USING "n=# and #": 2;4
```

Das ergibt `TOTAL $ 25.60`, `-3` und `n=2 and 4`. `100` in `##` ergibt `##`.

### IF

`IF` gibt es einzeilig und über mehrere Zeilen. `ELSE` und `ELIF` sind optional, `ENDIF` schließt den Block.

Kurz, eine Zeile. `n#` ist 2, gedruckt wird `two`.

```
n#:=2
IF n#=2 THEN PRINT "two"
```

Lang, mit `ELIF` und `ELSE`. `n#` ist 3, gedruckt wird `three`.

```
n#:=3
IF n#=2 THEN
  PRINT "two"
ELIF n#=3 THEN
  PRINT "three"
ELSE
  PRINT n#
ENDIF
```

### FOR

`FOR` zählt einschließlich der Grenzen. `STEP` setzt die Schrittweite, sonst ist sie 1. `DOWNTO` zählt abwärts und dreht ein angegebenes `STEP` um: `FOR i#:=10 DOWNTO 0 STEP -1` läuft deshalb nicht. `ENDFOR` oder `NEXT` schließen die Schleife. Der Variablenname dahinter ist optional. Liegt der Start schon hinter dem Ende, wird der Rumpf übersprungen.

Auch ein numerisches Feldelement kann zählen: `FOR a(9):=10 DOWNTO 0 STEP 2 PRINT a(9)`. Die Schleife wertet die Indizes beim Eintritt einmal aus. Bei der Langform bleibt der Abschluss leer (`NEXT`) oder wiederholt das Ziel mit denselben Indexausdrücken (`NEXT a(9)`). Das gilt auch für `ENDFOR`.

Gedruckt werden `1`, `2` und `3`.

```
FOR i#:=1 TO 3 DO
  PRINT i#
ENDFOR
```

### CASE

`CASE` wertet den Ausdruck einmal aus und vergleicht ihn mit den `WHEN`-Zeilen. Ohne Vergleichsoperator gilt Gleichheit. Ein Operator gilt für alle Ausdrücke der Zeile, ein Treffer genügt. Nach einem Treffer läuft der Block bis zum nächsten `WHEN`, `OTHERWISE` oder `ENDCASE`, und danach geht es hinter `ENDCASE` weiter. `OTHERWISE` fängt alles ab, was kein `WHEN` getroffen hat. Es darf fehlen.

Für `f` von 1 bis 10 druckt das Programm der Reihe nach `one`, `at most 2`, dreimal `none of these`, zweimal `six or seven`, zweimal `none of these` und `greater than 9`.

```
FOR f:=1 TO 10 DO
  PRINT f,": ",
  CASE f OF
  WHEN 1
    PRINT "one"
  WHEN <=2
    PRINT "at most 2"
  WHEN 6,7
    PRINT "six or seven"
  WHEN >9
    PRINT "greater than 9"
  OTHERWISE
    PRINT "none of these"
  ENDCASE
ENDFOR
```

### WHILE und REPEAT

`WHILE … DO` / `ENDWHILE` prüft vor dem Rumpf. Beide Schleifen drucken `1`, `2` und `3`.

```
n#:=0
WHILE n#<3 DO
  n#:=n#+1
  PRINT n#
ENDWHILE
```

`REPEAT` / `UNTIL` führt den Rumpf mindestens einmal aus.

```
n#:=0
REPEAT
  n#:=n#+1
  PRINT n#
UNTIL n#=3
```

### LOOP

`LOOP` / `ENDLOOP` wiederholt den Rumpf, bis `EXIT` ihn verlässt. `EXIT` springt hinter das `ENDLOOP` der nächsten umgebenden `LOOP`, auch aus `IF`, `WHILE` oder `FOR` darin. `EXIT WHEN` und `EXIT IF` verlassen die Schleife nur, wenn der Ausdruck wahr ist. `IF … THEN EXIT` ist dieselbe Form. `EXIT` außerhalb einer `LOOP` ist ein Fehler. `WHILE` und `REPEAT` fängt es nicht.

`NULL` tut nichts. Es füllt eine Stelle, an der eine Anweisung stehen muss.

Am Prompt bleibt `EXIT` ohne Zusatz das Kommando, das GoComal beendet.

Gedruckt werden `1`, `2` und `out`.

```
n:=0
LOOP
  n:+1
  IF n=3 THEN EXIT
  PRINT n
ENDLOOP
PRINT "out"
```

### STOP und END

`STOP` bricht den Lauf ab, schreibt `STOP` und kehrt zur Eingabe zurück. Ein Ausdruck dahinter wird mit ausgegeben. `END` beendet den Lauf still, folgende Zeilen laufen nicht mehr.

```
PRINT "a"
STOP
PRINT "b"
```

Gedruckt wird `a` und danach `STOP`. Die Zeile mit `b` läuft nicht. `CON` setzt genau dort fort, siehe Kommandos.

### TRAP

`TRAP` fängt einen Laufzeitfehler bis `ENDTRAP`. Der geschützte Teil steht direkt hinter `TRAP`. `HANDLER` ist optional und steht vor `ENDTRAP`.

Ohne Fehler läuft der geschützte Teil durch. `HANDLER` wird dann übersprungen, es geht hinter `ENDTRAP` weiter. Tritt ein Fehler auf und es gibt keinen `HANDLER`, wird der Fehler geschluckt und es geht ebenfalls hinter `ENDTRAP` weiter. Mit `HANDLER` springt der Lauf in den Handler. `ERRTEXT$` ist der Fehlertext, `ERRLINE` die Zeilennummer.

`RETRY` gibt es nur im Handler. Es setzt den geschützten Teil noch einmal an den Anfang. Ein Fehler im Handler selbst läuft nach außen, ein umgebendes `TRAP` kann ihn fangen. `STOP`, `END`, `RETURN`, `GOTO` und der Abbruch per Taste sind keine Fehler und werden nicht gefangen.

`TRAP ESC-` schaltet den Abbruch per Strg+C aus, `TRAP ESC+` wieder ein. Voreinstellung ist eingeschaltet, und jeder `RUN` beginnt wieder eingeschaltet. Bei ausgeschaltetem Abbruch wird Strg+C ignoriert, auch während `INPUT`.

```
TRAP
  PRINT 1/0
HANDLER
  PRINT ERRTEXT$
  PRINT ERRLINE
ENDTRAP
PRINT "next"
```

Gedruckt werden `Division durch 0`, die Zeilennummer der Division und `next`. Der Fehlertext kommt vom Interpreter und bleibt deutsch.

```
n:=0
TRAP
  n:=n+1
  IF n=1 THEN PRINT 1/0
  PRINT n
HANDLER
  RETRY
ENDTRAP
```

Der erste Durchlauf teilt durch null. `RETRY` zählt `n` auf 2 und druckt `2`.

### PROC und FUNC

`PROC` und `FUNC` dürfen im Text hinter dem Aufruf stehen. Der Aufruf ist der Name, optional mit `EXEC` davor. Ein Parameter ohne `REF` ist eine Kopie und lokal. `REF` übergibt die Variable selbst, eine Zuweisung ändert also den Aufrufer. Ein Feld wird als `name()` übergeben, mit `REF name()` als dasselbe Feld.

Ohne `CLOSED` gehören alle Namen außer den Parametern zur nächsten geschlossenen Umgebung. Das Hauptprogramm ist geschlossen, eine offene Prozedur darin sieht und ändert seine Variablen. `LOCAL` legt einen Namen trotzdem in der aktuellen Prozedur an, auch wenn sie offen ist. Ein nackter Name ist ein Skalar, Grenzen und `OF` folgen `DIM`. Derselbe Name weiter außen bleibt unberührt. `CLOSED` gibt der Prozedur einen eigenen Variablenraum. Namen von außen sind unsichtbar, bis `IMPORT` sie holt. `IMPORT` steht in der geschlossenen Prozedur und gilt für Variablen, die dort schon existieren. `IMPORT a()` holt ein Feld. `IMPORT umgebung: name` sucht die Variable in der genannten Prozedur; `_program` ist das Hauptprogramm. `GLOBAL` ist dasselbe wie `IMPORT`.

Gedruckt wird `Hello World` und danach `16`. Das Semikolon setzt das Leerzeichen zwischen den beiden Werten.

```
greet("World")
PRINT square(4)
PROC greet(name$)
  PRINT "Hello";name$
ENDPROC greet
FUNC square(n)
  RETURN n*n
ENDFUNC square
```

`RETURN` ohne Ausdruck verlässt eine Prozedur. In einer Funktion muss `RETURN` einen Wert haben, und die Funktion muss ihn erreichen. Der Name der Funktion bestimmt die Art des Rückgabewerts wie bei einer Variablen. Eine Prozedur mit `RETURN` und Wert ist ein Fehler.

`n` ist vorher 1. `inc` erhöht es auf 2, `add` erhöht nur seine Kopie. Danach ist `n` immer noch 2.

```
n:=1
inc(n)
PRINT n
add(n)
PRINT n
PROC inc(REF n)
  n:=n+1
ENDPROC inc
PROC add(n)
  n:=n+1
ENDPROC add
```

`hidden` druckt seine eigene 9. Das `x` des Hauptprogramms bleibt 1. `touch` holt dieses `x` und setzt es auf 5.

```
x:=1
hidden
PRINT x
touch
PRINT x
PROC hidden CLOSED
  x:=9
  PRINT x
ENDPROC hidden
PROC touch CLOSED
  IMPORT x
  x:=x+4
ENDPROC touch
```

`NAME` übergibt einen Ausdruck, der bei jedem Lesen im Aufrufer neu ausgerechnet wird. Eine Zuweisung an einen `NAME`-Parameter ist ein Fehler. `PROC c` und `FUNC f` verlangen eine Prozedur oder Funktion. Der Parameter verdeckt eine gleichnamige Routine, und der Aufruf führt die übergebene aus. Die Endung von `FUNC f` muss zur Endung des Funktionsnamens passen.

`EXTERNAL "datei"` lädt die Routine beim Aufruf aus einer Textdatei oder einer `.ccml`-Datei. Die Datei enthält genau diese Routine, verschachtelte Routinen eingeschlossen, und kein `DATA`. Steht hinter dem Namen eine Parameterliste, muss sie zur Datei passen; die Namen der Parameter dürfen abweichen. Eine konstante Zeichenkette bleibt nach dem ersten Aufruf geladen, `STATIC` erzwingt das auch bei einem Ausdruck, `DYNAMIC` liest die Datei bei jedem Aufruf neu. Der Dateiname wird im Aufrufer ausgerechnet.

Geschachtelte `PROC`- und `FUNC`-Definitionen sind nur innerhalb einer Prozedur oder Funktion erlaubt, nicht in `IF`, `CASE`, `TRAP` oder in einer Schleife.

### DIM, Felder und Teilzeichenketten

`DIM` legt Felder an. Die Untergrenze ist 1, `low:high` setzt beide Grenzen. Mehrere Dimensionen stehen durch Kommas. Ein Feld hat höchstens 100000 Elemente. Neue Elemente sind 0 oder eine leere Zeichenkette. Indizes sind Ganzzahlen.

`s$(start:ende)` ist die Teilzeichenkette, Positionen ab 1, beide Enden einschließlich. Die Zuweisung füllt den Ausschnitt auf seine Breite auf und schneidet Überlänge mit Leerzeichen ab.

Bei einem Feld steht der Ausschnitt hinter dem Index. `PRINT a$(1)(1:2)` zeigt die ersten beiden Zeichen von `a$(1)`. `a$(1)(1:2):="ab"` ersetzt sie.

Gedruckt werden `10`, `11`, `12345`, `234` und `ab345`. Ohne `OF 5` bliebe `"123456789"` vollständig, und die letzte Zeile wäre `ab3456789`.

```
DIM a(2,2), s$ OF 5
a(1,1):=10
a(2,2):=a(1,1)+1
s$:="123456789"
PRINT a(1,1)
PRINT a(2,2)
PRINT s$
PRINT s$(2:4)
s$(1:2):="ab"
PRINT s$
```

### INPUT

`INPUT` liest eine Zeile von der Tastatur. Die Eingabeaufforderung endet mit einem Doppelpunkt, danach kommen die Variablen. Mehrere Werte stehen durch Kommas. Zeichenketten dürfen in Anführungszeichen stehen. Ein Feld ohne Index verbraucht einen Wert und schreibt ihn in jedes Element.

Die Eingabe `Ada, 7` füllt die beiden Variablen. Danach druckt das Programm `Ada` und `7`.

```
INPUT "Name and age: ": name$, age#
PRINT name$
PRINT age#
```

### DATA, READ, RESTORE

`DATA` sammelt die Werte in der Reihenfolge der Zeilennummern. `READ` nimmt den nächsten Wert und weist ihn zu. Ein Feld ohne Index liest ein Element je Feldplatz, der letzte Index läuft zuerst. `EOD` ist 1, wenn nichts mehr übrig ist. `RESTORE` setzt den Lesezeiger wieder an den Anfang, `RESTORE marke` auf das erste `DATA` hinter dieser Marke.

```
WHILE NOT EOD DO
  READ a$
  PRINT a$
ENDWHILE
RESTORE
READ a$
PRINT a$
DATA "one","two"
```

Die Schleife druckt `one` und `two`. Danach steht der Lesezeiger am Ende, `RESTORE` holt ihn zurück, und das letzte `READ` druckt noch einmal `one`.

```
RESTORE later
READ a$
PRINT a$
DATA "before"
later:
DATA "after"
```

Hier wird `before` übersprungen. Gedruckt wird `after`.

### OPEN, CLOSE und Dateien

`#` steht beim Eintippen für das Schlüsselwort `FILE`. `OPEN # 1,"a",READ` ist dasselbe wie `OPEN FILE 1,"a",READ`.

`OPEN FILE n,name$,READ` öffnet eine vorhandene Datei zum Lesen. `OPEN FILE n,name$,WRITE` legt sie neu an und schreibt sie von vorn. `OPEN FILE n,name$,APPEND` öffnet eine vorhandene Datei und schreibt hinter dem letzten Wert; fehlt sie, ist das ein Fehler. `n` ist eine Ganzzahl von 1 bis 32767. Dieselbe Nummer darf nicht zweimal offen sein. `CLOSE FILE n,m` schließt die genannten Dateien, `CLOSE` ohne Zusatz alle. `NEW`, `RUN` und `EXIT` schließen sie ebenfalls.

GoComal liest sequenzielle Dateien zeilenweise. `EOF(n)` schaut nach, ob noch eine Zeile folgt, ohne sie zu verbrauchen. Lesefehler wie eine zu lange Zeile meldet der erste Zugriff darauf (`READ FILE`, `INPUT FILE` oder `EOF`), nicht schon `OPEN`.

`WRITE FILE n: a,b$` schreibt Variablen. Ein Feld ohne Index schreibt alle Elemente. `READ FILE n: a,b$` liest sie wieder ein. Ein Feld ohne Index füllt alle Elemente. Danach steht der Lesezeiger hinter dem letzten gelesenen Wert. `EOF(n)` ist 1, wenn nichts mehr folgt. Lesen über das Ende hinaus ist ein Fehler. Eine zum Lesen geöffnete Datei nimmt kein Schreiben an, eine zum Schreiben geöffnete kein Lesen. Zum Lesen dessen, was gerade geschrieben wurde, die Datei schließen und mit `READ` neu öffnen.

`READ`/`WRITE` speichern jeden Wert in einer eigenen Zeile. Zahlen erscheinen wie bei `PRINT`, Zeichenketten in Anführungszeichen. Ein Anführungszeichen in der Zeichenkette wird verdoppelt, ein Zeilenumbruch als `\n`.

`PRINT FILE n: ausdruck, ausdruck` schreibt Ausdrücke als Text, ebenfalls einen Wert pro Zeile, ohne Anführungszeichen. `USING` formatiert die Zeile wie am Bildschirm. `;` und `,` ändern an der Datei nichts. `TAB` gilt nicht für Dateien. `INPUT FILE n: var, var` liest je eine Zeile und deutet sie nach der Art der Variable, wie `INPUT` von der Tastatur. Ein Feld ohne Index liest eine Zeile und schreibt sie in jedes Element. Anführungszeichen am Rand fallen weg.

Gedruckt wird `Ada 7`.

```
OPEN FILE 1,"names.dat",WRITE
name$:="Ada"
age#:=7
WRITE FILE 1: name$, age#
CLOSE FILE 1
OPEN FILE 1,"names.dat",READ
WHILE NOT EOF(1) DO
  READ FILE 1: name$, age#
  PRINT name$, " ", age#
ENDWHILE
CLOSE
```

Die Datei `names.dat` entsteht im Arbeitsverzeichnis.

`OPEN FILE n,name$,RANDOM länge` öffnet eine Datei mit fester Satzlänge in Bytes, von 1 bis 65535. Fehlt sie, wird sie außer bei `READ ONLY` angelegt. `READ ONLY` oder `READONLY` verbietet das Schreiben, `WRITEONLY` das Lesen. Jeder Zugriff nennt die Satznummer ab 1 und betrifft nur diesen Satz. Beim Schreiben wird der Satz komplett ersetzt. Passt der Inhalt nicht hinein, ist das ein Fehler. Eine Satznummer hinter dem Ende füllt die Lücke mit leeren Sätzen. `EOF(n)` ist bei einer `RANDOM`-Datei 1, solange noch kein Satz existiert.

```
OPEN FILE 2,"rnd.dat",RANDOM 32
WRITE FILE 2,1: name$, age#
CLOSE FILE 2
OPEN FILE 2,"rnd.dat",RANDOM 32 READONLY
READ FILE 2,1: name$, age#
CLOSE
```

### SELECT, Verzeichnisse und das System

`SELECT OUTPUT name$` hängt jede folgende Ausgabe (`PRINT` und Ähnliches) an die Datei an. Eine neue Datei wird angelegt. `SELECT OUTPUT ""` schreibt wieder auf den Bildschirm. `SELECT INPUT name$` lässt `INPUT` aus der Datei lesen. `SELECT INPUT ""` liest wieder von der Tastatur. Am Ende von `RUN` schließt GoComal diese Umleitung. Im Direktmodus bleibt sie, bis sie aufgehoben oder mit `NEW` oder `EXIT` geschlossen wird.

`DELETE name$` und `DEL name$` löschen eine Datei. Ein Verzeichnis löscht `RMDIR`. `MKDIR name$` legt ein Verzeichnis an, `CHDIR name$` wechselt hinein. `DIR` listet die Namen im Arbeitsverzeichnis, einen je Zeile und sortiert. `DIR muster$` schränkt ein, zum Beispiel `DIR "*.cml"`. `DIR$` ist der aktuelle Pfad.

`UNIT name$` setzt das Laufwerk, zum Beispiel `UNIT "C:"`. Unter Windows wechselt das den Datenträger. `UNIT$` liefert das aktuelle Laufwerk. `OS befehl$` und `PASS befehl$` geben den Text an das Betriebssystem weiter und schreiben seine Ausgabe. Eine leere Zeichenkette öffnet keine Shell.

### Bildschirm

`PAGE` löscht den Bildschirm. `CURSOR spalte, zeile` setzt die Schreibmarke. Beide Angaben sind Ganzzahlen ab 0, die Spalte zuerst. `CURSOR 0,0` ist die linke obere Ecke. Die Steuerung geht als ANSI-Folge an die aktuelle Ausgabe, auch an eine Datei von `SELECT OUTPUT`.

`TRACE on` schreibt vor jeder ausgeführten Programmzeile ihren Quelltext. `TRACE off` schaltet das aus. Die Einstellung bleibt über `RUN` und `NEW` erhalten, bis sie ausgeschaltet wird. Die Zeile `TRACE on` selbst erscheint erst, wenn die Verfolgung schon an war.

### GOTO

`name:` ist eine Marke. `GOTO name` springt dorthin. Der Sprung bleibt im Hauptprogramm oder in derselben Prozedur. `GOTO` im Direktmodus ist ein Fehler.

Gedruckt wird nur `yes`.

```
GOTO there
PRINT "no"
there:
PRINT "yes"
```

## 8. Kommandos

| Kommando | Wirkung |
| --- | --- |
| `RUN` | Prüft die Struktur und führt das Programm ab der kleinsten Zeilennummer aus. |
| `RUN "datei.cml"` | Lädt, prüft und startet ein anderes Programm. |
| `LIST` | Zeigt das Programm, einen Zeilenbereich oder eine `PROC`/`FUNC`. Ein Dateiname schreibt das Listing in eine Datei. |
| `AUTO` | Vergibt beim Eingeben fortlaufende Zeilennummern. |
| `NEW` | Löscht das Programm. |
| `LOAD` | Ersetzt das Programm durch eine Datei. Ohne Namen gilt die letzte Datei von `LOAD`, `SAVE` oder `RUN`. Der Lauf startet erst mit `RUN`. |
| `SAVE` | Schreibt das Programm. Ohne Namen gilt die letzte Datei. `.cml` ist Text wie `LIST`, `.ccml` ist binär. |
| `ENTER` | Fügt die Programmzeilen einer Textdatei ein. Gleich nummerierte Zeilen werden ersetzt, der Rest bleibt. |
| `DEL`, `DELETE` | Löschen einen Zeilenbereich. Mit einer Zeichenkette löschen sie eine Datei. |
| `RENUM`, `RENUMBER` | Nummerieren neu. |
| `EDIT` | Bietet die Zeilen eines Bereichs zum Ändern an. |
| `SCAN` | Prüft die Struktur, ohne das Programm auszuführen. |
| `CON` | Setzt nach `STOP`, Strg+C oder einem nicht abgefangenen Fehler fort. |
| `EXIT`, `QUIT` | Am Prompt beenden sie GoComal. Im Programm verlässt `EXIT` die nächste `LOOP`. `QUIT` gibt es nur am Prompt. |
| `ENV` | Wechselt das Programm im Speicher. Ohne Namen listet es die Umgebungen. `MAIN` ist die erste. |

`RUN prog$+".cml"` wertet den Dateinamen vor dem Wechsel aus. Das geht am Prompt und im Programm, auch mit `.ccml`. Ist die Datei leer, nicht lesbar oder syntaktisch bzw. strukturell fehlerhaft, bleibt das bisherige Programm erhalten. Im Programm kann `TRAP` diesen Fehler abfangen. Bei Erfolg beginnt ein neuer Lauf mit leeren Variablen und ohne Rückkehr zum Aufrufer. `RUN` ohne Dateinamen gibt es nur am Prompt.

`LOAD`, `SAVE` und `ENTER` nehmen den Dateinamen in Anführungszeichen oder als Pfad. Eine Gerätenummer wie auf dem C64 wird ignoriert. `LOAD` und `SAVE` ohne Namen verwenden den letzten erfolgreichen Namen. Fehlt der noch, ist das ein Fehler. `ENTER` liest nur Text und erwartet Programmzeilen.

```
> LOAD "examples/hello.cml"
> LOAD examples/hello.cml
> LOAD "examples/hello.cml", 8
> SAVE examples/hello.cml
> SAVE examples/hello.ccml
```

`.cml` und jede andere Endung sind Text, so wie `LIST` ihn zeigt. `.ccml` (compiled COMAL) ist eine binäre Datei mit denselben Quellzeilen. Nach `LOAD` liegt das Programm wieder als Text im Speicher. Kommentare und die eingegebene Schreibweise bleiben in der `.ccml`-Datei erhalten. Der Pfad gilt relativ zum Arbeitsverzeichnis. Schlägt das Lesen oder die Syntax einer Zeile fehl, bleibt das bisherige Programm stehen.

`LIST` ohne Bereich zeigt das ganze Programm. Der Bereich hat dieselbe Form wie bei `DEL`. Fehlen in dem Bereich Zeilen, bleibt die Ausgabe leer. Strg+C bricht die Ausgabe auf dem Bildschirm ab und schreibt `STOP`. Das Programm bleibt. `LIST name` zeigt die `PROC` oder `FUNC` dieses Namens, einschließlich verschachtelter Routinen, bis zum passenden `ENDPROC` oder `ENDFUNC`. Ein Dateiname in Anführungszeichen schreibt die Ausgabe in eine Datei, im selben Text wie `SAVE`. Die Einrückung ist die des ganzen Programms, auch wenn `FOR` oder `PROC` vor dem Bereich stehen.

```
> LIST 20
> LIST -30
> LIST 40-
> LIST 10-50
> LIST "liste.txt"
> LIST 10-50,"liste.txt"
> LIST greet
> LIST square,"square.cml"
```

`AUTO` schaltet auf die Eingabe von Programmzeilen um. Die nächste Zeilennummer steht als Prompt. `AUTO` beginnt bei 10 und zählt in Zehnerschritten. `AUTO 100` setzt den Start, `AUTO 100,5` Start und Schritt, `AUTO ,20` nur den Schritt. Eine Eingabe ohne eigene Nummer bekommt die angebotene Nummer. Eine Eingabe mit eigener Nummer ändert eine andere Zeile und lässt die Folge stehen, außer sie trifft genau die angebotene Nummer. Eine leere Eingabe beendet `AUTO`. Eine fehlerhafte Zeile behält ihre Nummer, damit sie wiederholt werden kann. Passt die nächste Nummer nicht mehr in 1 bis 9999, endet `AUTO` nach der letzten gültigen Zeile. Kommandos wie `LIST` oder `RUN` sind in diesem Modus Programmzeilen. Dafür zuerst die leere Eingabe.

```
> AUTO 100,10
100 PRINT "a"
110 PRINT "b"
120
>
```

`DEL` ohne Bereich ist ein Fehler.

```
> DEL 20
> DEL -30
> DEL 40-
> DEL 10-50
```

`DEL n` löscht eine Zeile, `DEL -n` die Zeilen 1 bis n, `DEL n-` die Zeilen n bis 9999, `DEL n-m` den Bereich einschließlich beider Enden. `DELETE` tut für Zeilen dasselbe. `DEL "datei"` und `DELETE "datei"` löschen eine Datei.

`RENUM` ohne Angaben beginnt bei 10 und zählt in Zehnerschritten. `RENUM 100` setzt den Start, `RENUM 100,5` Start und Schritt, `RENUM ,20` nur den Schritt. Start und Schritt sind mindestens 1. Passt eine neue Nummer nicht mehr in 1 bis 9999, bleibt die alte Nummerierung. Marken sind Namen, `RENUM` schreibt sie nicht um. `RENUMBER` tut dasselbe.

`EDIT` ohne Bereich bietet jede Zeile an, `EDIT 20`, `EDIT -30`, `EDIT 40-` und `EDIT 10-50` einen Bereich wie bei `DEL`. GoComal zeigt die Zeile und liest eine neue. Eine leere Eingabe lässt die Zeile stehen. Eine Zeile mit Nummer ersetzt oder löscht wie am Prompt. Ein Syntaxfehler beendet `EDIT`, die bisherigen Änderungen bleiben. Strg+C beendet `EDIT` und schreibt `STOP`.

`CON` gilt nur im Direktmodus. Nach `STOP` geht es in der nächsten Zeile weiter, nach Strg+C noch einmal in der unterbrochenen Zeile, nach einem nicht abgefangenen Fehler noch einmal in der fehlerhaften Zeile. Der Abbruch schreibt `STOP`. Zuweisungen im Direktmodus bleiben erhalten und ändern das unterbrochene Programm mit. `RUN` beginnt immer vorn und schaltet den Tastenabbruch wieder ein. Eine Änderung am Programmtext (`LOAD`, `NEW`, eine neue oder gelöschte Zeile, `DEL`, `RENUM`) verwirft die Fortsetzung. `CON` meldet dann, dass kein Programm unterbrochen ist.

Steht `STOP` in einer Prozedur, läuft `CON` in dieser Prozedur weiter. Endet sie, geht es in der Zeile nach dem Aufruf weiter. Steht `STOP` in einer Funktion, die mitten in einem Ausdruck aufgerufen wurde, gilt dasselbe: nach dem Ende der Funktion kommt die Zeile nach dem Aufruf, der Ausdruck wird nicht an der alten Stelle weitergerechnet.

Ein nicht abgefangener Fehler in einer Prozedur oder Funktion beendet diesen Aufruf. `CON` führt dann die aufrufende Zeile noch einmal aus.

## 9. Beispiele

```
> LOAD examples/hello.cml
> RUN
Hello, World
1
2
3
```

| Datei | Inhalt |
| --- | --- |
| `examples/hello.cml` | Zuweisung, `PRINT`, `FOR` |
| `examples/loop.cml` | `WHILE` und `IF`/`ELSE` |
| `examples/proc.cml` | Prozedur und Funktion |
| `examples/closed.cml` | `REF`, `CLOSED`, `IMPORT` |
| `examples/dim.cml` | Feld und Teilzeichenkette |
| `examples/data.cml` | `DATA`, `READ`, `RESTORE`, `EOD` |
| `examples/jump.cml` | Marke und `GOTO` |
| `examples/functions.cml` | Eingebaute Funktionen |
| `examples/case.cml` | `CASE` / `WHEN` / `OTHERWISE` |
| `examples/output.cml` | `ZONE`, `TAB`, `PRINT USING` |
| `examples/trap.cml` | `TRAP`, `RETRY`, `CON` nach `STOP` |
| `examples/file.cml` | `OPEN`, `WRITE FILE`, `READ FILE`, `EOF` |
| `examples/files.cml` | `APPEND`, `PRINT FILE`, `INPUT FILE`, `RANDOM` |
| `examples/multi.cml` | Mehrere Anweisungen in einer Zeile |
| `examples/opencomal/` | Fester Satz für die OpenComal-Kompatibilität |
| `examples/opencomal/assign.cml` | `:+`, `:-`, `EOR`, Kurzschluss, Funktionen, Feld |
| `examples/opencomal/compat.cml` | Potenzen, Teilzeichenketten von Feldelementen, indizierte `FOR`-Zähler |
| `examples/opencomal/loop.cml` | `LOOP`, `EXIT`, `EXIT WHEN`, `NULL` |
| `examples/opencomal/params.cml` | `LOCAL`, `NAME`, `PROC`-Parameter, `IMPORT _program:` |
| `examples/opencomal/select.cml` | `SELECT OUTPUT`, `SELECT INPUT`, `DELETE` |
| `examples/opencomal/external.cml` | `EXTERNAL`, Modul `mod.cml` |
| `examples/opencomal/screen.cml` | `PAGE`, `CURSOR`, `TRACE` |

## 10. Noch nicht umgesetzt

`PEEK`, `POKE` und `SYS` spricht der Tokenizer. Auf dem PC meldet GoComal, dass der Befehl auf dieser Hardwareplattform nicht unterstützt wird, ob als Anweisung oder im Ausdruck.

Was gegenüber OpenComal schon da ist, noch fehlt oder bewusst anders bleibt, steht in [opencomal-abgleich.md](opencomal-abgleich.md).
