# GoComal

GoComal is a COMAL-80 interpreter for the PC. The language follows the [COMAL kernel in the C64 Wiki](https://www.c64-wiki.de/wiki/Comal). Graphics, sprites, sound, and the full OpenComal set in `doc/opencomal.md` are outside that kernel. The description of the language follows the layout of OpenComal from chapter 5 onward.

The German handbook is [benutzer.md](benutzer.md).

Programs are text files with line numbers. The examples live in `examples/`.

## 1. Starting

Go has to be installed. From the project directory:

```
scripts\build.cmd
scripts\start.cmd
```

`build.cmd` produces `bin\gocomal.exe`. `start.cmd` rebuilds and starts the program.

After the banner the prompt is `READY>` and the cursor is a block. From the second input onward the prompt is `>`. An empty input does nothing. End of input (on Windows Ctrl+Z, then Enter) leaves GoComal the same way `EXIT` and `QUIT` do. Ctrl+C interrupts a running `RUN`, including during `INPUT`, and a `LIST` on the screen.

A program file may be given on the command line. It is loaded and the prompt stays open. `-run` loads the file, runs it, and leaves the process once the program has finished. `-check` loads the file, checks syntax and structure the same way `SCAN` does, and leaves the process without running the program. Success prints nothing and returns 0. In both modes the banner and version are printed only with `-v`. Errors and the program's own output are always printed.

```
gocomal examples\hello.cml
gocomal -run examples\hello.cml
gocomal -check examples\data.cml
```

Errors are printed as `err: …`.

## 2. The program

Each `ENV` environment has its own program in memory. GoComal starts in `MAIN`. Line numbers determine the order of program lines.

A line that starts with a number from 1 to 9999 is stored. The same number replaces the old line. A line that is only the number deletes it. A line is stored only when the parser accepts it.

```
> 10 PRINT "Hello"
> 20 name$:="World"
> 10
```

Anything else runs at once: commands and single statements.

```
> a:=2
> PRINT a*3+1
7
```

Use `;` to separate simple statements on one line. `//` starts a comment that runs to the end of the line. Inside a string, `//` stays text. `SAVE` and `LIST` keep comments.

Keywords and names ignore case. `LIST` prints keywords in upper case, indents `IF`, loops, and `PROC`/`FUNC` by two spaces, and leaves names as they were typed. Line numbers are four digits.

`RUN` and `SCAN` check the structure first. An open or crossed structure means nothing runs. Multiline blocks need matching ends: `IF` and `ENDIF`, `CASE` and `ENDCASE`, `FOR` and `ENDFOR` or `NEXT`, `WHILE` and `ENDWHILE`, `REPEAT` and `UNTIL`, `LOOP` and `ENDLOOP`, `PROC` and `ENDPROC`, `FUNC` and `ENDFUNC`. An `EXTERNAL` declaration stands alone. `LIST name` shows just its declaration line. A procedure or label may occur only once. `SCAN` prints nothing when the structure is sound.

## 3. Variables

The last character of the name sets the type.

| Name | Type | Limits |
| --- | --- | --- |
| `a`, `summe` | floating point | `float64` |
| `n#`, `i#` | integer | −32768 to 32767 |
| `s$`, `name$` | string | 40 characters, then cut off |

A name starts with a letter or an underscore. After that, letters, digits, and underscores are allowed. `_program` is the main program's name for `IMPORT`. An apostrophe inside a name, as in `set'color`, is not part of a name.

`DIM s$ OF 80` sets the maximum length. A longer assignment is cut off. `DIM` without array bounds applies only to strings. A string without `DIM` is limited to 40 characters.

Assigning the wrong type is an error. `a#:=1/2` fails because the result is floating point. `a#:=INT(3.9)` is allowed because `INT` yields an integer. Reading an unknown variable is an error. GoComal does not silently create it as 0.

`RUN` clears the variables from direct mode and then keeps the variables of the run. `NEW` clears the program and keeps the variables.

## 4. Expressions and operators

Numbers are integers, decimals, and exponential form: `2`, `1.5`, `.5`, `1E-2`. A leading minus is an operator.

Strings are in double quotes. A quote inside the text is written twice: `"say ""hello"""`.

`TRUE` is 1, `FALSE` is 0. In a condition every value other than 0 is true. `EOD` is 1 when `READ` has nothing left, otherwise 0.

Operators, from tightest to loosest:

1. `^` and `↑`, right to left: `2^3^2` is 512
2. Unary `+` and `-`: `-2^2` is −4, `(-2)^2` is 4, `2^-2` is 0.25
3. `*`, `/`, `DIV`, `MOD`
4. `+`, `-`. `+` joins strings
5. `<`, `<=`, `=`, `>=`, `>`, `<>`, and `IN`
6. `NOT`
7. `AND` and `AND THEN`
8. `OR`, `OR THEN`, and `EOR`

`AND`, `OR`, `EOR`, and `NOT` are logical and yield 0 or 1. `EOR` is true when exactly one side is true. `DIV` divides toward 0: `-7 DIV 2` is −3. The second operand of `MOD` must be positive. Division by 0 is an error.

`AND THEN` and `OR THEN` do not evaluate the right side once the result is settled. `0 AND THEN 1/0` is 0. `1 OR THEN 1/0` is 1. `AND` and `OR` without `THEN` always evaluate both sides.

`IN` searches for one string inside another and returns the position starting at 1. If it is missing, the result is 0. `"" IN "abc"` is 0.

## 5. Assignment

```
a := 2
name$ = "World"
```

`:=` is assignment. A single `=` in that place means the same. Inside an expression `=` stays a comparison. `:+` adds the value to the current contents. For a string it appends. `:-` subtracts and applies only to numbers. If the variable does not exist yet, `:+` and `:-` are errors. `DO`, `THEN`, and `OF` may be left out where they only make the line easier to read.

When the left side is an array without an index, `:=` writes the same value into every element. `:+` and `:-` then apply to each element. `DIM` has to come first.

Several statements may share a line. `;` separates them.

```
a:=1; b:=2; PRINT a+b
```

Inside `PRINT` the semicolon still separates values. A further statement starts when `;` is followed by an assignment or a keyword: `PRINT a; b:=1` prints `a` and then assigns `b`. A one-line `IF`, `FOR`, or `WHILE` includes only the immediately following statement. Anything after the next `;` runs afterwards, outside the body. `FOR i#:=1 TO 3 DO s:=s+1; PRINT s` counts three times and prints `s` once. `ENDIF`, `ELSE`, `PROC`, and the other statements that open or close a block stand alone on the line.

## 6. Built-in functions

General form: `NAME(expression)`. `RND` may also be written without parentheses. Angles for `SIN`, `COS`, `TAN`, and `ATN` are in radians.

Number in, number out:

| Function | Result |
| --- | --- |
| `ABS(x)` | Absolute value. The type stays integer or floating point. |
| `SGN(x)` | −1, 0, or 1 |
| `INT(x)` | Integer part toward 0. `INT(-3.7)` is −3. |
| `SQR(x)` | Square root. A negative number is an error. |
| `EXP(x)` | e to the power x |
| `LOG(x)` | Base-10 logarithm. The argument must be positive. |
| `LN(x)` | Natural logarithm. The argument must be positive. |
| `SIN(x)`, `COS(x)`, `TAN(x)` | Sine, cosine, tangent |
| `ATN(x)` | Arctangent |
| `ACS(x)`, `ASN(x)` | Arccosine and arcsine. The argument must lie between −1 and 1. |
| `DEG(x)` | Degrees from radians. `DEG(PI)` is 180. |
| `RAD(x)` | Radians from degrees. |
| `FRAC(x)` | The part after `INT(x)`. `FRAC(-3.5)` is −0.5. |
| `ROUND(x)` | Nearest integer. A 5 after the decimal point rounds away from 0. `ROUND(2.5)` is 3 and `ROUND(-1.5)` is −2. |
| `PI` | The circle constant, with no argument. |
| `RND` | Floating-point number from 0 up to but not including 1 |
| `RND(x)` | Integer from 0 to x, both ends included |
| `RND(x,y)` | Integer from x to y, both ends included |
| `EOF(n)` | 1 when file n has nothing left to read, otherwise 0 |

String in, number out:

| Function | Result |
| --- | --- |
| `LEN(s$)` | Number of characters |
| `VAL(s$)` | The whole string must be a number. Spaces at the ends are dropped. `VAL(" 12")` is 12, `VAL("1.5")` is 1.5. |
| `ORD(s$)` | Character code of the first character. An empty string is an error. |

Number in, string out:

| Function | Result |
| --- | --- |
| `CHR$(n)` | The character with code n. Allowed codes are 0 to 255. |
| `STR$(n)` | The same spelling `PRINT` uses for the number. `STR$(1/2)` is `"0.5"`. |
| `SPC$(n)` | n spaces. Allowed values are 0 to 32767. |

`ERRTEXT$`, `ERRLINE`, and `ERR` take no argument and belong to a `TRAP` handler. `ERRTEXT$` is the text of the last caught error, `ERRLINE` its line number. `ERR` is 0 until an error has been caught, and 1 after that. OpenComal distinguishes error numbers; GoComal does not. Before the first error the text is empty and the numbers are 0.

## 7. Statements

### PRINT

`PRINT` writes the values. A semicolon between two values inserts one space. A comma moves to the start of the next print zone. `ZONE 0` is the default: the comma then inserts nothing. `ZONE n` sets the width. `ZONE 5` makes `PRINT "A","B","C"` appear as `A    B    C`. A negative width is an error. `NEW` resets the zone to 0.

`TAB(n)` places the next output at column n. The first column is 1. Allowed values are 1 to 255. If the column is already behind the current position, the position stays. A comma follows `TAB` so that zone 0 does not insert another space: `PRINT TAB(5),"*"`.

A separator at the end suppresses the line break. `PRINT` without an expression writes a blank line. Floating point appears in short form. `PRINT 1/2` yields `0.5`.

`PRINT USING` fills a picture. `#` is a digit place, `.` is the decimal point and needs at least one `#` on each side. A minus directly in front of the field is the sign and sits against the digits. Leading zeros become spaces. Fractional digits stay. If the integer part does not fit, every place of the field becomes `#`.

```
PRINT USING "TOTAL $###.##": 25.6
PRINT USING "##": -3
PRINT USING "n=# and #": 2;4
```

That yields `TOTAL $ 25.60`, `-3`, and `n=2 and 4`. `100` in `##` yields `##`.

### IF

`IF` exists on one line and across several lines. `ELSE` and `ELIF` are optional. `ENDIF` closes the block.

Short form, one line. `n#` is 2, and the program prints `two`.

```
n#:=2
IF n#=2 THEN PRINT "two"
```

Long form, with `ELIF` and `ELSE`. `n#` is 3, and the program prints `three`.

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

`FOR` counts through both ends. `STEP` sets the step, otherwise it is 1. `DOWNTO` counts downward and flips a given `STEP`: `FOR i#:=10 DOWNTO 0 STEP -1` therefore does not run. `ENDFOR` or `NEXT` closes the loop. The variable name after it is optional. If the start is already past the end, the body is skipped.

A numeric array element can serve as the counter: `FOR a(9):=10 DOWNTO 0 STEP 2 PRINT a(9)`. The loop evaluates the indices once on entry. In a multiline loop, use `NEXT` alone or repeat the counter with the same index expressions (`NEXT a(9)`). The same applies to `ENDFOR`.

The program prints `1`, `2`, and `3`.

```
FOR i#:=1 TO 3 DO
  PRINT i#
ENDFOR
```

### CASE

`CASE` evaluates the expression once and compares it with the `WHEN` lines. Without a relational operator the test is equality. One operator applies to every expression on the line, and one match is enough. After a match the block runs until the next `WHEN`, `OTHERWISE`, or `ENDCASE`, and then execution continues after `ENDCASE`. `OTHERWISE` catches everything no `WHEN` matched. It may be left out.

For `f` from 1 to 10 the program prints, in order, `one`, `at most 2`, `none of these` three times, `six or seven` twice, `none of these` twice, and `greater than 9`.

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

### WHILE and REPEAT

`WHILE … DO` / `ENDWHILE` tests before the body. Both loops print `1`, `2`, and `3`.

```
n#:=0
WHILE n#<3 DO
  n#:=n#+1
  PRINT n#
ENDWHILE
```

`REPEAT` / `UNTIL` runs the body at least once.

```
n#:=0
REPEAT
  n#:=n#+1
  PRINT n#
UNTIL n#=3
```

### LOOP

`LOOP` / `ENDLOOP` repeats the body until `EXIT` leaves it. `EXIT` jumps past the `ENDLOOP` of the nearest enclosing `LOOP`, including from an `IF`, `WHILE`, or `FOR` inside it. `EXIT WHEN` and `EXIT IF` leave the loop only when the expression is true. `IF … THEN EXIT` is the same form. `EXIT` outside a `LOOP` is an error. It does not leave `WHILE` or `REPEAT`.

`NULL` does nothing. It fills a place where a statement is required.

At the prompt, `EXIT` with nothing after it remains the command that leaves GoComal.

The program prints `1`, `2`, and `out`.

```
n:=0
LOOP
  n:+1
  IF n=3 THEN EXIT
  PRINT n
ENDLOOP
PRINT "out"
```

### STOP and END

`STOP` breaks the run, writes `STOP`, and returns to the prompt. An expression after it is printed as well. `END` ends the run quietly. Later lines do not run.

```
PRINT "a"
STOP
PRINT "b"
```

The program prints `a` and then `STOP`. The line with `b` does not run. `CON` continues at that point. See Commands.

### TRAP

`TRAP` catches a runtime error up to `ENDTRAP`. The protected part follows `TRAP` directly. `HANDLER` is optional and stands before `ENDTRAP`.

With no error the protected part runs through. `HANDLER` is then skipped and execution continues after `ENDTRAP`. If an error occurs and there is no `HANDLER`, the error is swallowed and execution also continues after `ENDTRAP`. With a `HANDLER` the run jumps into the handler. `ERRTEXT$` is the error text, `ERRLINE` the line number.

`RETRY` exists only in the handler. It starts the protected part again from the beginning. An error inside the handler itself propagates outward, where an enclosing `TRAP` can catch it. `STOP`, `END`, `RETURN`, `GOTO`, and a key interrupt are not errors and are not caught.

`TRAP ESC-` turns the Ctrl+C interrupt off, and `TRAP ESC+` turns it on again. It starts on, and every `RUN` starts on again. While it is off, Ctrl+C is ignored, including during `INPUT`.

```
TRAP
  PRINT 1/0
HANDLER
  PRINT ERRTEXT$
  PRINT ERRLINE
ENDTRAP
PRINT "next"
```

The program prints `Division durch 0`, the line number of the division, and `next`. The error text is the interpreter message.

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

The first pass divides by zero. `RETRY` counts `n` up to 2 and prints `2`.

### PROC and FUNC

`PROC` and `FUNC` may stand in the text after the call. The call is the name, optionally with `EXEC` in front. A parameter without `REF` is a copy and is local. `REF` passes the variable itself, so an assignment changes the caller. An array is passed as `name()`, and as `REF name()` it is the same array.

Without `CLOSED`, every name except the parameters belongs to the nearest closed environment. The main program is closed, so an open procedure there sees and changes its variables. `LOCAL` still creates a name in the current procedure, even when that procedure is open. A bare name is a scalar; bounds and `OF` follow `DIM`. A name of the same spelling further out is left unchanged. `CLOSED` gives the procedure its own variable space. Names from outside are invisible until `IMPORT` fetches them. `IMPORT` stands inside the closed procedure and applies to variables that already exist there. `IMPORT a()` fetches an array. `IMPORT environment: name` looks the variable up in the named procedure; `_program` is the main program. `GLOBAL` is the same statement as `IMPORT`.

The program prints `Hello World` and then `16`. The semicolon supplies the space between the two values.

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

`RETURN` without an expression leaves a procedure. In a function `RETURN` must have a value, and the function must reach it. The function name sets the type of the return value the same way a variable name does. A procedure with `RETURN` and a value is an error.

`n` is 1 beforehand. `inc` raises it to 2. `add` raises only its copy. Afterward `n` is still 2.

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

`hidden` prints its own 9. The main program's `x` stays 1. `touch` fetches that `x` and sets it to 5.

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

`NAME` passes an expression that is evaluated again in the caller on every read. Assigning to a `NAME` parameter is an error. `PROC c` and `FUNC f` require a procedure or a function. The parameter hides a routine of the same name, and a call runs the routine that was passed in. The suffix of `FUNC f` must match the suffix of the function name.

`EXTERNAL "file"` loads the routine from a text file or a `.ccml` file when it is called. The file contains exactly that routine, including nested routines, and no `DATA`. If the stub has a parameter list, it must match the file; the parameter names may differ. A constant string stays loaded after the first call, `STATIC` forces that even for an expression, and `DYNAMIC` reads the file again on every call. The file name is evaluated in the caller.

Nested `PROC` and `FUNC` definitions are allowed only inside a procedure or function, not inside `IF`, `CASE`, `TRAP`, or a loop.

### DIM, arrays, and substrings

`DIM` creates arrays. The lower bound is 1. `low:high` sets both bounds. Several dimensions are separated by commas. An array has at most 100000 elements. New elements are 0 or an empty string. Indexes are integers.

`s$(start:end)` is the substring. Positions start at 1 and both ends are included. Assignment pads the slice to its width and cuts excess with spaces.

For an array, put the slice after the index. `PRINT a$(1)(1:2)` shows the first two characters of `a$(1)`. `a$(1)(1:2):="ab"` replaces them.

The program prints `10`, `11`, `12345`, `234`, and `ab345`. Without `OF 5`, `"123456789"` would stay complete, and the last line would be `ab3456789`.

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

`INPUT` reads one line from the keyboard. The prompt ends with a colon, then the variables follow. Several values are separated by commas. Strings may be written in quotes. An array without an index consumes one value and writes it into every element.

The input `Ada, 7` fills both variables. The program then prints `Ada` and `7`.

```
INPUT "Name and age: ": name$, age#
PRINT name$
PRINT age#
```

### DATA, READ, RESTORE

`DATA` collects the values in line-number order. `READ` takes the next value and assigns it. An array without an index reads one value per element, and the last index runs first. `EOD` is 1 when nothing is left. `RESTORE` puts the read pointer back at the start. `RESTORE label` puts it on the first `DATA` after that label.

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

The loop prints `one` and `two`. The read pointer is then at the end. `RESTORE` brings it back, and the last `READ` prints `one` once more.

```
RESTORE later
READ a$
PRINT a$
DATA "before"
later:
DATA "after"
```

Here `before` is skipped. The program prints `after`.

### OPEN, CLOSE, and files

`#` stands for the keyword `FILE` while typing. `OPEN # 1,"a",READ` is the same as `OPEN FILE 1,"a",READ`.

`OPEN FILE n,name$,READ` opens an existing file for reading. `OPEN FILE n,name$,WRITE` creates it and writes it from the start. `OPEN FILE n,name$,APPEND` opens an existing file and writes after the last value; a missing file is an error. `n` is an integer from 1 to 32767. The same number must not be open twice. `CLOSE FILE n,m` closes the named files. `CLOSE` without anything else closes all of them. `NEW`, `RUN`, and `EXIT` close them as well.

GoComal reads sequential files one line at a time. `EOF(n)` checks for another line without consuming it. A read error such as an overlong line is reported when `READ FILE`, `INPUT FILE`, or `EOF` first reaches it, not at `OPEN`.

`WRITE FILE n: a,b$` writes variables. An array without an index writes every element. `READ FILE n: a,b$` reads them back. An array without an index fills every element. The read pointer then stands after the last value read. `EOF(n)` is 1 when nothing follows. Reading past the end is an error. A file opened for reading accepts no writing, and a file opened for writing accepts no reading. To read what was just written, close the file and open it again with `READ`.

`READ`/`WRITE` store each value on its own line. Numbers appear as they do with `PRINT`. Strings are in quotes. A quote inside the string is doubled. A line break is written as `\n`.

`PRINT FILE n: expression, expression` writes expressions as text, again one value per line, without quotes. `USING` formats the line as it does on the screen. `;` and `,` do not change the file. `TAB` does not apply to files. `INPUT FILE n: var, var` reads one line per variable and interprets it according to the variable's type, like `INPUT` from the keyboard. An array without an index reads one line and writes it into every element. Quotes at both ends are removed.

The program prints `Ada 7`.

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

The file `names.dat` appears in the working directory.

`OPEN FILE n,name$,RANDOM length` opens a file with a fixed record length in bytes, from 1 to 65535. A missing file is created unless opened for `READ ONLY`. `READ ONLY` or `READONLY` forbids writing, `WRITEONLY` forbids reading. Each access targets one record, numbered from 1. A write replaces the whole record. If the contents do not fit, that is an error. A record number past the end fills the gap with empty records. For a `RANDOM` file, `EOF(n)` is 1 while no record exists yet.

```
OPEN FILE 2,"rnd.dat",RANDOM 32
WRITE FILE 2,1: name$, age#
CLOSE FILE 2
OPEN FILE 2,"rnd.dat",RANDOM 32 READONLY
READ FILE 2,1: name$, age#
CLOSE
```

### SELECT, directories, and the system

`SELECT OUTPUT name$` appends every following output (`PRINT` and the like) to the file. A new file is created. `SELECT OUTPUT ""` writes to the screen again. `SELECT INPUT name$` makes `INPUT` read from the file. `SELECT INPUT ""` reads from the keyboard again. At the end of `RUN`, GoComal closes this redirection. In direct mode it stays until it is cleared or closed by `NEW` or `EXIT`.

`DELETE name$` and `DEL name$` delete a file. `RMDIR` removes a directory. `MKDIR name$` creates a directory, and `CHDIR name$` changes into one. `DIR` lists the names in the working directory, one per line, sorted. `DIR pattern$` narrows the list, for example `DIR "*.cml"`. `DIR$` is the current path.

`UNIT name$` sets the drive, for example `UNIT "C:"`. On Windows that changes the volume. `UNIT$` returns the current drive. `OS command$` and `PASS command$` pass the text to the operating system and write its output. An empty string does not open a shell.

### Screen

`PAGE` clears the screen. `CURSOR column, row` places the cursor. Both values are integers starting at 0, the column first. `CURSOR 0,0` is the upper left corner. The control sequence is ANSI and goes to the current output, including a file from `SELECT OUTPUT`.

`TRACE on` writes the source of each program line before it runs. `TRACE off` turns that off. The setting stays across `RUN` and `NEW` until it is turned off. The line `TRACE on` itself is shown only when tracing was already on.

### GOTO

`name:` is a label. `GOTO name` jumps there. The jump stays in the main program or in the same procedure. `GOTO` in direct mode is an error.

The program prints only `yes`.

```
GOTO there
PRINT "no"
there:
PRINT "yes"
```

## 8. Commands

| Command | Effect |
| --- | --- |
| `RUN` | Checks the structure and runs the program from the smallest line number. |
| `RUN "file.cml"` | Loads, checks, and starts another program. |
| `LIST` | Shows the program, a line range, or one `PROC`/`FUNC`. A file name writes the listing to a file. |
| `AUTO` | Supplies line numbers while lines are typed. |
| `NEW` | Clears the program. |
| `LOAD` | Replaces the program with a file. Without a name, the last file from `LOAD`, `SAVE`, or `RUN` is used. The run starts only with `RUN`. |
| `SAVE` | Writes the program. Without a name, the last file is used. `.cml` is text as `LIST` shows it, `.ccml` is binary. |
| `ENTER` | Inserts the program lines of a text file. Lines with the same number are replaced; the rest stays. |
| `DEL`, `DELETE` | Delete a line range. With a string, they delete a file. |
| `RENUM`, `RENUMBER` | Renumber the lines. |
| `EDIT` | Offers the lines of a range for changing. |
| `SCAN` | Checks the structure without running the program. |
| `CON` | Continues after `STOP`, Ctrl+C, or an error that was not caught. |
| `EXIT`, `QUIT` | At the prompt they leave GoComal. In a program `EXIT` leaves the nearest `LOOP`. `QUIT` exists only at the prompt. |
| `ENV` | Switches the program in memory. Without a name it lists the environments. `MAIN` is the first one. |

`RUN prog$+".cml"` evaluates the file name before switching programs. It works at the prompt and in a program, including with `.ccml` files. If the file is empty, unreadable, or fails syntax or structure checks, the current program stays in memory. A program can catch this error with `TRAP`. On success the new program starts with cleared variables and does not return to the caller. `RUN` without a file name is only available at the prompt.

`LOAD`, `SAVE`, and `ENTER` take the file name in quotes or as a path. A device number as on the C64 is ignored. `LOAD` and `SAVE` without a name use the last successful name. If there is none yet, that is an error. `ENTER` reads only text and expects program lines.

```
> LOAD "examples/hello.cml"
> LOAD examples/hello.cml
> LOAD "examples/hello.cml", 8
> SAVE examples/hello.cml
> SAVE examples/hello.ccml
```

`.cml` and any other extension are text, the way `LIST` shows it. `.ccml` (compiled COMAL) is a binary file of the same source lines. After `LOAD` the program is text in memory again. Comments and the spelling that was entered stay in the `.ccml` file. The path is relative to the working directory. If reading fails, or a line has a syntax error, the program already in memory stays.

`LIST` without a range shows the whole program. The range has the same form as for `DEL`. If the range contains no lines, the output stays empty. Ctrl+C stops the output on the screen and prints `STOP`. The program stays. `LIST name` shows the `PROC` or `FUNC` of that name, including nested routines, through the matching `ENDPROC` or `ENDFUNC`. A file name in quotes writes the output to a file, in the same text `SAVE` uses. The indentation is that of the whole program, even when `FOR` or `PROC` stands before the range.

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

`AUTO` switches to entering program lines. The next line number is the prompt. `AUTO` starts at 10 and steps by 10. `AUTO 100` sets the start, `AUTO 100,5` sets start and step, `AUTO ,20` sets only the step. An input without its own number receives the offered number. An input with its own number changes another line and leaves the sequence where it is, unless that number is exactly the one on offer. An empty input ends `AUTO`. A faulty line keeps its number so it can be typed again. When the next number would no longer fit in 1 to 9999, `AUTO` ends after the last valid line. Commands such as `LIST` or `RUN` are program lines in this mode. Leave with an empty input first.

```
> AUTO 100,10
100 PRINT "a"
110 PRINT "b"
120
>
```

`DEL` without a range is an error.

```
> DEL 20
> DEL -30
> DEL 40-
> DEL 10-50
```

`DEL n` deletes one line, `DEL -n` deletes lines 1 through n, `DEL n-` deletes lines n through 9999, and `DEL n-m` deletes the range including both ends. `DELETE` does the same for lines. `DEL "file"` and `DELETE "file"` delete a file.

`RENUM` without arguments starts at 10 and steps by 10. `RENUM 100` sets the start, `RENUM 100,5` sets start and step, `RENUM ,20` sets only the step. Start and step are at least 1. If a new number would no longer fit in 1 to 9999, the old numbering stays. Labels are names. `RENUM` does not rewrite them. `RENUMBER` does the same.

`EDIT` without a range offers every line. `EDIT 20`, `EDIT -30`, `EDIT 40-`, and `EDIT 10-50` take a range as `DEL` does. GoComal shows the line and reads a new one. An empty input leaves the line as it is. A line with a number replaces or deletes it the same way as at the prompt. A syntax error ends `EDIT`, and the changes already made stay. Ctrl+C ends `EDIT` and prints `STOP`.

`CON` is a direct-mode command only. After `STOP` execution continues at the next line. After Ctrl+C it runs the interrupted line again. After an error that was not caught, it runs the faulty line again. The interrupt prints `STOP`. Assignments in direct mode are kept and change the interrupted program. `RUN` always starts from the beginning and turns the key interrupt on again. A change to the program text (`LOAD`, `NEW`, a new or deleted line, `DEL`, `RENUM`) drops the continuation. `CON` then reports that no program is interrupted.

If `STOP` stands inside a procedure, `CON` continues inside that procedure. When it ends, execution continues at the line after the call. The same holds when `STOP` stands inside a function that was called in the middle of an expression: after the function ends, execution continues at the line after the call. The expression is not resumed in the middle.

An uncaught error inside a procedure or function ends that call. `CON` then runs the calling line again.

## 9. Examples

```
> LOAD examples/hello.cml
> RUN
Hello, World
1
2
3
```

| File | Contents |
| --- | --- |
| `examples/hello.cml` | Assignment, `PRINT`, `FOR` |
| `examples/loop.cml` | `WHILE` and `IF`/`ELSE` |
| `examples/proc.cml` | Procedure and function |
| `examples/closed.cml` | `REF`, `CLOSED`, `IMPORT` |
| `examples/dim.cml` | Array and substring |
| `examples/data.cml` | `DATA`, `READ`, `RESTORE`, `EOD` |
| `examples/jump.cml` | Label and `GOTO` |
| `examples/functions.cml` | Built-in functions |
| `examples/case.cml` | `CASE` / `WHEN` / `OTHERWISE` |
| `examples/output.cml` | `ZONE`, `TAB`, `PRINT USING` |
| `examples/trap.cml` | `TRAP`, `RETRY`, `CON` after `STOP` |
| `examples/file.cml` | `OPEN`, `WRITE FILE`, `READ FILE`, `EOF` |
| `examples/files.cml` | `APPEND`, `PRINT FILE`, `INPUT FILE`, `RANDOM` |
| `examples/multi.cml` | Several statements on one line |
| `examples/opencomal/` | Fixed suite for OpenComal compatibility |
| `examples/opencomal/assign.cml` | `:+`, `:-`, `EOR`, short-circuit, functions, arrays |
| `examples/opencomal/compat.cml` | Powers, substrings of array elements, indexed `FOR` counters |
| `examples/opencomal/loop.cml` | `LOOP`, `EXIT`, `EXIT WHEN`, `NULL` |
| `examples/opencomal/params.cml` | `LOCAL`, `NAME`, a `PROC` parameter, `IMPORT _program:` |
| `examples/opencomal/select.cml` | `SELECT OUTPUT`, `SELECT INPUT`, `DELETE` |
| `examples/opencomal/external.cml` | `EXTERNAL`, module `mod.cml` |
| `examples/opencomal/screen.cml` | `PAGE`, `CURSOR`, `TRACE` |

## 10. Not implemented yet

The tokenizer recognizes `PEEK`, `POKE`, and `SYS`. On the PC, GoComal reports that the command is not supported on this hardware platform, whether it is used as a statement or inside an expression.

What is already present compared with OpenComal, what is still missing, and what stays different on purpose is listed in [opencomal-abgleich.md](opencomal-abgleich.md).
