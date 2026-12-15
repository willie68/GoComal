package runtime

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/willie68/gocomal/internal/program"
)

func runSrc(t *testing.T, src string) (string, error) {
	t.Helper()
	lines, err := program.ParseSource(src)
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	var buf bytes.Buffer
	err = Run(p, NewEnv(), &buf)
	return buf.String(), err
}

func mustRun(t *testing.T, src, want string) {
	t.Helper()
	got, err := runSrc(t, src)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestSeveralStatements(t *testing.T) {
	mustRun(t, "10 a:=1; b:=2; PRINT a+b\n", "3\n")
	mustRun(t, "10 PRINT \"A\";\"B\"; c:=7\n20 PRINT c\n", "A B\n7\n")
	mustRun(t, "10 a:=1\n20 IF a=1 THEN PRINT \"yes\"; b:=0\n30 PRINT b\n", "yes\n0\n")
	mustRun(t, "10 s:=0\n20 FOR i#:=1 TO 3 DO s:=s+1; PRINT s\n", "3\n")
	mustRun(t, "10 GOTO there; PRINT \"no\"\n20 there:\n30 PRINT \"yes\"\n", "yes\n")
	mustRun(t, "10 STOP; PRINT \"no\"\n", "STOP\n")
	mustRun(t, "10 FUNC f(n)\n20 RETURN n; a:=1\n30 ENDFUNC\n40 PRINT f(2)\n", "2\n")

	_, err := runSrc(t, "10 PRINT 1; ENDIF\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "allein")
}

type escapeWriter struct {
	buf   bytes.Buffer
	mark  string
	fired bool
}

func (w *escapeWriter) Write(p []byte) (int, error) {
	n, err := w.buf.Write(p)
	if !w.fired && strings.Contains(w.buf.String(), w.mark) {
		w.fired = true
		atomic.StoreInt32(&escapeReq, 1)
	}
	return n, err
}

func TestEscapeAndContinue(t *testing.T) {
	mustRun(t, "10 TRAP ESC-\n20 PRINT 1\n", "1\n")
	mustRun(t, "10 TRAP ESC+\n20 PRINT 2\n", "2\n")

	lines, err := program.ParseSource("10 PRINT \"a\"\n20 PRINT \"b\"\n30 PRINT \"c\"\n")
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	env := NewEnv()
	w := &escapeWriter{mark: "a\n"}
	require.NoError(t, RunInput(p, env, w, nil))
	assert.Equal(t, "a\nSTOP\n", w.buf.String())
	require.NoError(t, Continue(env, w, nil))
	assert.Equal(t, "a\nSTOP\nb\nc\n", w.buf.String())

	lines, err = program.ParseSource("10 TRAP ESC-\n20 PRINT \"a\"\n30 PRINT \"b\"\n")
	require.NoError(t, err)
	p = program.New()
	p.SetLines(lines)
	w = &escapeWriter{mark: "a\n"}
	require.NoError(t, Run(p, NewEnv(), w))
	assert.Equal(t, "a\nb\n", w.buf.String())
}

func TestExpressions(t *testing.T) {
	mustRun(t, "10 a:=2\n20 b:=a*3+1\n30 PRINT \"Result = \";b\n", "Result =  7\n")
	mustRun(t, "10 PRINT 1/2\n", "0.5\n")
	mustRun(t, "10 PRINT 1+2*3\n", "7\n")
	mustRun(t, "10 PRINT 2^3^2\n", "512\n")
	mustRun(t, "10 PRINT NOT 1=0\n", "1\n")
	mustRun(t, "10 PRINT NOT 1 AND 0\n", "0\n")
	mustRun(t, "10 PRINT 1 OR 0\n", "1\n")
	mustRun(t, "10 PRINT 7 DIV 2\n", "3\n")
	mustRun(t, "10 PRINT -7 DIV 2\n", "-3\n")
	mustRun(t, "10 PRINT 7 MOD 2\n", "1\n")
	mustRun(t, "10 PRINT \"ab\"+\"cd\"\n", "abcd\n")
	mustRun(t, "10 PRINT \"b\" IN \"abc\"\n", "2\n")
	mustRun(t, "10 PRINT \"\" IN \"abc\"\n", "0\n")
	mustRun(t, "10 PRINT \"a\"<\"b\"\n", "1\n")
	mustRun(t, "10 PRINT \"x\";\n20 PRINT \"y\"\n", "x y\n")
}

func TestTypesAndErrors(t *testing.T) {
	mustRun(t, "10 a#:=1+2\n20 PRINT a#\n", "3\n")

	_, err := runSrc(t, "10 a#:=1/2\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Ganzzahl")

	_, err = runSrc(t, "10 a#:=40000\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "32767")

	long := strings.Repeat("a", 44)
	got, err := runSrc(t, "10 a$:=\""+long+"\"\n20 PRINT a$\n")
	require.NoError(t, err)
	assert.Equal(t, strings.Repeat("a", 40)+"\n", got)

	_, err = runSrc(t, "10 PRINT a\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Laufzeitfehler in 10")
	assert.Contains(t, err.Error(), "nicht definiert")

	_, err = runSrc(t, "10 PRINT 1/0\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Division durch 0")
}

func TestControl(t *testing.T) {
	mustRun(t, "10 FOR i#:=1 TO 3 DO PRINT i#\n", "1\n2\n3\n")
	mustRun(t, "10 FOR i#:=1 TO 5 STEP 2 DO PRINT i#\n", "1\n3\n5\n")
	mustRun(t, "10 FOR i#:=3 DOWNTO 1 DO PRINT i#\n", "3\n2\n1\n")
	mustRun(t, "10 FOR i#:=10 DOWNTO 0 STEP -1 DO PRINT \"no\"\n20 PRINT \"x\"\n", "x\n")
	mustRun(t, "10 FOR i#:=1 TO 0 DO\n20 PRINT i#\n30 ENDFOR\n40 PRINT \"after\"\n", "after\n")

	mustRun(t, `
0010 n#:=0
0020 WHILE n#<3 DO
0030   n#:=n#+1
0040   IF n#=2 THEN
0050     PRINT "two"
0060   ELSE
0070     PRINT n#
0080   ENDIF
0090 ENDWHILE
`, "1\ntwo\n3\n")

	mustRun(t, "10 n#:=0\n20 REPEAT\n30 n#:=n#+1\n40 PRINT n#\n50 UNTIL n#=3\n", "1\n2\n3\n")

	mustRun(t, `
10 IF TRUE THEN
20   IF FALSE THEN
30     PRINT "no"
40   ELSE
50     PRINT "yes"
60   ENDIF
70 ELSE
80   PRINT "outer"
90 ENDIF
100 PRINT "end"
`, "yes\nend\n")

	mustRun(t, `
10 IF FALSE THEN
20   PRINT "no"
30 ELSE
40   IF FALSE THEN
50     PRINT "n2"
60   ELIF TRUE THEN
70     PRINT "e2"
80   ELSE
90     PRINT "n3"
100  ENDIF
110 ENDIF
`, "e2\n")

	mustRun(t, "10 PRINT \"a\"\n20 STOP\n30 PRINT \"b\"\n", "a\nSTOP\n")
	mustRun(t, "10 PRINT \"a\"\n20 END\n30 PRINT \"b\"\n", "a\n")
	mustRun(t, "10 FOR i#:=1 TO 2 DO\n20 FOR j#:=1 TO 2 DO PRINT j#\n30 ENDFOR\n", "1\n2\n1\n2\n")
	mustRun(t, "10 FOR i#:=1 TO 2 DO\n20 PRINT i#\n30 NEXT i#\n", "1\n2\n")
}

func TestStructureErrorsDoNotRun(t *testing.T) {
	got, err := runSrc(t, "10 IF TRUE THEN\n20 PRINT 1\n")
	require.Error(t, err)
	assert.Equal(t, "", got)
	assert.Contains(t, err.Error(), "ENDIF")

	got, err = runSrc(t, "10 FOR i#:=1 TO 2 DO\n20 IF TRUE THEN\n30 ENDFOR\n")
	require.Error(t, err)
	assert.Equal(t, "", got)
	assert.Contains(t, err.Error(), "passt nicht")

	_, err = runSrc(t, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Kein Programm")
}

func TestProceduresDataGoto(t *testing.T) {
	mustRun(t, `
10 greet("World")
20 PRINT square(4)
30 PROC greet(name$)
40   PRINT "Hello";name$
50 ENDPROC greet
60 FUNC square(n)
70   RETURN n*n
80 ENDFUNC square
`, "Hello World\n16\n")

	mustRun(t, `
10 x:=1
20 inc
30 PRINT x
40 PROC inc
50   x:=x+1
60 ENDPROC
`, "2\n")

	mustRun(t, `
10 n:=5
20 mal(3)
30 PRINT n
40 PROC mal(n)
50   PRINT n
60 ENDPROC
`, "3\n5\n")

	mustRun(t, `
10 DIM a(2,2), s$ OF 5
20 a(1,1):=10
30 a(2,2):=a(1,1)+1
40 s$:="123456789"
50 PRINT a(1,1)
60 PRINT a(2,2)
70 PRINT s$
80 PRINT s$(2:4)
90 s$(1:2):="ab"
100 PRINT s$
`, "10\n11\n12345\n234\nab345\n")

	mustRun(t, `
10 WHILE NOT EOD DO
20   READ a$
30   PRINT a$
40 ENDWHILE
50 RESTORE
60 READ a$
70 PRINT a$
80 daten:
90 DATA "one","two"
`, "one\ntwo\none\n")

	mustRun(t, `
10 RESTORE later
20 READ a$
30 PRINT a$
40 DATA "before"
50 later:
60 DATA "after"
`, "after\n")

	mustRun(t, `
10 GOTO there
20 PRINT "no"
30 there:
40 PRINT "yes"
`, "yes\n")

	got, err := runSrc(t, "10 PROC a\n20 PRINT 1\n")
	require.Error(t, err)
	assert.Equal(t, "", got)
	assert.Contains(t, err.Error(), "ENDPROC")

	_, err = runSrc(t, "10 FUNC f(n)\n20 ENDFUNC\n30 PRINT f(1)\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "RETURN")

	_, err = runSrc(t, "10 GOTO fehlt\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Marke")
}

func TestInput(t *testing.T) {
	lines, err := program.ParseSource("10 INPUT \"Name: \": n$, a#\n20 PRINT n$\n30 PRINT a#\n")
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	var buf bytes.Buffer
	err = RunInput(p, NewEnv(), &buf, strings.NewReader("Ada, 7\n"))
	require.NoError(t, err)
	assert.Equal(t, "Name: Ada\n7\n", buf.String())
}

func TestExampleFiles(t *testing.T) {
	cases := []struct {
		file string
		want string
	}{
		{"proc.cml", "Hello World\n16\n"},
		{"closed.cml", "2\n9\n2\n6\n"},
		{"dim.cml", "10\n11\n12345\n234\nab345\n"},
		{"data.cml", "one\ntwo\none\n"},
		{"jump.cml", "yes\n"},
		{"functions.cml", "ABS(-4) = 4\nSGN(-2) = -1\nSGN(0) = 0\nINT(-3.7) = -3\nSQR(9) = 3\nLOG(100) = 2\nEXP(0) = 1\nSIN(0) = 0\nCOS(0) = 1\nTAN(0) = 0\nATN(0) = 0\nLEN(\"Hello\") = 5\nORD(\"A\") = 65\nCHR$(65) = A\nSTR$(1/2) = 0.5\nVAL(\" 12\") = 12\nVAL(\"1.5\") = 1.5\nRND(0) = 0\nRND(4,4) = 4\n"},
		{"case.cml", "1: one\n2: at most 2\n3: none of these\n4: none of these\n5: none of these\n6: six or seven\n7: six or seven\n8: none of these\n9: none of these\n10: greater than 9\n"},
		{"output.cml", "A    B    C\nABC\nA B\n    *\nTOTAL $ 25.60\n-3\n##\n"},
		{"trap.cml", "Error in 40: Division durch 0\n1\ndone\nSTOP\n"},
		{"multi.cml", "3\nA B\n7\nyes\n0\n3\n"},
	}
	for _, c := range cases {
		lines, err := program.ParseFile("../../examples/" + c.file)
		require.NoError(t, err, c.file)
		p := program.New()
		p.SetLines(lines)
		var buf bytes.Buffer
		require.NoError(t, Run(p, NewEnv(), &buf), c.file)
		assert.Equal(t, c.want, buf.String(), c.file)
	}
}

func TestPrintLayout(t *testing.T) {
	mustRun(t, "10 PRINT \"a\";\"b\"\n20 PRINT \"a\",\"b\"\n", "a b\nab\n")
	mustRun(t, "10 ZONE 5\n20 PRINT \"A\",\"B\",\"C\"\n", "A    B    C\n")
	mustRun(t, "10 PRINT TAB(5),\"X\"\n20 PRINT \"ab\";TAB(2),\"Z\"\n", "    X\nab Z\n")
	mustRun(t, "10 PRINT USING \"TOTAL $###.##\": 25.6\n20 PRINT USING \"##\": -3\n30 PRINT USING \"##\": 100\n40 PRINT USING \"#.#\": 1.26\n50 PRINT USING \"n=# und #\": 2;4\n", "TOTAL $ 25.60\n-3\n##\n1.3\nn=2 und 4\n")

	_, err := runSrc(t, "10 ZONE -1\n")
	require.Error(t, err)
	_, err = runSrc(t, "10 PRINT TAB(0)\n")
	require.Error(t, err)
	_, err = runSrc(t, "10 PRINT USING \"#\": \"a\"\n")
	require.Error(t, err)
}

func TestCase(t *testing.T) {
	mustRun(t, `
10 FOR f:=1 TO 10 DO
20   CASE f OF
30   // comment
40   WHEN 1
50     PRINT "one"
60   WHEN <=2
70     PRINT "smaller"
80   WHEN 6,7
90     PRINT "six"
100  WHEN >9
110    PRINT "large"
120  OTHERWISE
130    PRINT "none"
140  ENDCASE
150 ENDFOR
`, "one\nsmaller\nnone\nnone\nnone\nsix\nsix\nnone\nnone\nlarge\n")

	mustRun(t, `
10 a:=1
20 b:=2
30 CASE a OF
40 WHEN 1
50   CASE b OF
60   WHEN 2
70     PRINT "inner"
80   ENDCASE
90   PRINT "outer"
100 ENDCASE
110 PRINT "after"
`, "inner\nouter\nafter\n")

	mustRun(t, "10 CASE \"b\" OF\n20 WHEN \"a\",\"b\"\n30 PRINT \"yes\"\n40 ENDCASE\n", "yes\n")

	got, err := runSrc(t, "10 CASE 1 OF\n20 PRINT 1\n")
	require.Error(t, err)
	assert.Equal(t, "", got)
	assert.Contains(t, err.Error(), "ENDCASE")

	_, err = runSrc(t, "10 WHEN 1\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "WHEN ohne CASE")

	_, err = runSrc(t, "10 CASE 1 OF\n20 OTHERWISE\n30 WHEN 1\n40 ENDCASE\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "WHEN nach OTHERWISE")
}

func TestRefClosedImport(t *testing.T) {
	mustRun(t, `
10 n:=1
20 inc(n)
30 PRINT n
40 add(n)
50 PRINT n
60 PROC inc(REF n)
70   n:=n+1
80 ENDPROC
90 PROC add(n)
100  n:=n+1
110 ENDPROC
`, "2\n2\n")

	mustRun(t, `
10 x:=1
20 hidden
30 PRINT x
40 PROC hidden CLOSED
50   x:=9
60   PRINT x
70 ENDPROC
`, "9\n1\n")

	mustRun(t, `
10 x:=1
20 touch
30 PRINT x
40 PROC touch CLOSED
50   IMPORT x
60   x:=x+4
70 ENDPROC
`, "5\n")

	mustRun(t, `
10 DIM a(1)
20 a(1):=1
30 both(a())
40 PRINT a(1)
50 PROC both(REF a())
60   a(1):=a(1)+1
70 ENDPROC
`, "2\n")

	mustRun(t, `
10 x:=1
20 outer
30 PRINT x
40 PROC outer CLOSED
50   x:=2
60   inner
70   PRINT x
80   PROC inner
90     x:=x+1
100  ENDPROC inner
110 ENDPROC outer
`, "3\n1\n")

	_, err := runSrc(t, "10 IMPORT x\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "IMPORT")
	_, err = runSrc(t, "10 PROC p(REF n)\n20 ENDPROC\n30 p(1)\n")
	require.Error(t, err)
}

func TestBuiltins(t *testing.T) {
	mustRun(t, "10 PRINT ABS(-4)\n20 PRINT SGN(-2)\n30 PRINT SGN(0)\n40 PRINT INT(-3.7)\n50 PRINT SQR(9)\n", "4\n-1\n0\n-3\n3\n")
	mustRun(t, "10 PRINT LOG(100)\n20 PRINT EXP(0)\n30 PRINT SIN(0)\n40 PRINT COS(0)\n50 PRINT ATN(0)\n", "2\n1\n0\n1\n0\n")
	mustRun(t, "10 PRINT LEN(\"äb\")\n20 PRINT ORD(\"A\")\n30 PRINT CHR$(65)\n40 PRINT STR$(1/2)\n50 PRINT VAL(\" 12\")\n60 PRINT VAL(\"1.5\")\n", "2\n65\nA\n0.5\n12\n1.5\n")
	mustRun(t, "10 n#:=INT(3.9)\n20 PRINT n#\n", "3\n")
	mustRun(t, "10 PRINT RND(0)\n", "0\n")

	mustRun(t, `
10 FOR i#:=1 TO 40 DO
20   x:=RND
30   IF x<0 OR x>=1 THEN PRINT "bad"
40   n#:=RND(5,2)
50   IF n#<2 OR n#>5 THEN PRINT "bad"
60 ENDFOR
`, "")

	_, err := runSrc(t, "10 PRINT SQR(-1)\n")
	require.Error(t, err)
	_, err = runSrc(t, "10 PRINT LOG(0)\n")
	require.Error(t, err)
	_, err = runSrc(t, "10 PRINT CHR$(300)\n")
	require.Error(t, err)
	_, err = runSrc(t, "10 PRINT ORD(\"\")\n")
	require.Error(t, err)
}

func TestEnvSurvivesRun(t *testing.T) {
	lines, err := program.ParseSource("10 a:=7\n")
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	env := NewEnv()
	require.NoError(t, env.Set("A", Value{Kind: valInt, Int: 1}))
	var buf bytes.Buffer
	require.NoError(t, Run(p, env, &buf))
	v, err := env.Get("A")
	require.NoError(t, err)
	assert.Equal(t, valFloat, v.Kind)
	assert.Equal(t, 7.0, v.Float)
}

func TestTrap(t *testing.T) {
	mustRun(t, `
10 TRAP
20 PRINT 1/0
30 HANDLER
40 PRINT ERRTEXT$
50 PRINT ERRLINE
60 ENDTRAP
70 PRINT "next"
`, "Division durch 0\n20\nnext\n")

	mustRun(t, `
10 TRAP
20 PRINT 1/0
30 PRINT "no"
40 ENDTRAP
50 PRINT "next"
`, "next\n")

	mustRun(t, `
10 TRAP
20 PRINT "ok"
30 HANDLER
40 PRINT "no"
50 ENDTRAP
60 PRINT "after"
`, "ok\nafter\n")

	mustRun(t, `
10 n:=0
20 TRAP
30 n:=n+1
40 IF n=1 THEN PRINT 1/0
50 PRINT n
60 HANDLER
70 RETRY
80 ENDTRAP
`, "2\n")

	_, err := runSrc(t, "10 TRAP\n20 PRINT 1\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "TRAP ohne ENDTRAP")

	_, err = runSrc(t, "10 RETRY\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "RETRY nur im HANDLER")
}

func TestCon(t *testing.T) {
	lines, err := program.ParseSource("10 x:=1\n20 STOP\n30 x:=x+1\n40 PRINT x\n")
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	env := NewEnv()
	var buf bytes.Buffer
	require.NoError(t, Run(p, env, &buf))
	assert.Equal(t, "STOP\n", buf.String())
	require.NoError(t, env.Set("X", Value{Kind: valFloat, Float: 10}))
	buf.Reset()
	require.NoError(t, Continue(env, &buf, nil))
	assert.Equal(t, "11\n", buf.String())
	require.Error(t, Continue(env, &buf, nil))

	lines, err = program.ParseSource("10 PROC p\n20 PRINT \"a\"\n30 STOP\n40 PRINT \"b\"\n50 ENDPROC p\n60 EXEC p\n70 PRINT \"c\"\n")
	require.NoError(t, err)
	p = program.New()
	p.SetLines(lines)
	env = NewEnv()
	buf.Reset()
	require.NoError(t, Run(p, env, &buf))
	assert.Equal(t, "a\nSTOP\n", buf.String())
	buf.Reset()
	require.NoError(t, Continue(env, &buf, nil))
	assert.Equal(t, "b\nc\n", buf.String())

	lines, err = program.ParseSource("10 PRINT 1/0\n20 PRINT \"never\"\n")
	require.NoError(t, err)
	p = program.New()
	p.SetLines(lines)
	env = NewEnv()
	buf.Reset()
	err = Run(p, env, &buf)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Division durch 0")
	buf.Reset()
	err = Continue(env, &buf, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Division durch 0")

	env.DropCont()
	require.Error(t, Continue(env, &buf, nil))
}

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.ToSlash(filepath.Join(dir, "probe.dat"))
	src := fmt.Sprintf(`
10 OPEN FILE 1,"%s",WRITE
20 name$:="Ada"
30 age#:=7
40 greeting$:="say ""hi"""
50 WRITE FILE 1: name$, age#, greeting$
60 DIM a(2)
70 a(1):=1
80 a(2):=2
90 WRITE FILE 1: a
100 CLOSE FILE 1
110 OPEN FILE 1,"%s",READ
120 WHILE NOT EOF(1) DO
130   READ FILE 1: name$, age#, greeting$
140   PRINT name$, " ", age#
150   PRINT greeting$
160   DIM b(2)
170   READ FILE 1: b
180   PRINT b(1)
190   PRINT b(2)
200 ENDWHILE
210 PRINT EOF(1)
220 CLOSE
`, path, path)
	mustRun(t, src, "Ada 7\nsay \"hi\"\n1\n2\n1\n")

	env := NewEnv()
	t.Cleanup(env.CloseFiles)
	run := func(text string) error {
		lines, err := program.ParseSource(text)
		require.NoError(t, err)
		p := program.New()
		p.SetLines(lines)
		return Run(p, env, &bytes.Buffer{})
	}
	err := run(fmt.Sprintf("10 OPEN FILE 1,\"%s\",READ\n20 WRITE FILE 1: x\n30 x:=1\n", path))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nur zum Lesen")

	err = run("10 OPEN FILE 1,\"fehlt-gocomal.dat\",READ\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nicht gefunden")

	err = run(fmt.Sprintf(`
10 OPEN FILE 1,"%s",READ
20 READ FILE 1: a$, n#, g$
30 DIM b(2)
40 READ FILE 1: b
50 READ FILE 1: extra
`, path))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Dateiende")
}

func TestFileModes(t *testing.T) {
	dir := t.TempDir()
	seq := filepath.ToSlash(filepath.Join(dir, "seq.dat"))
	rnd := filepath.ToSlash(filepath.Join(dir, "rnd.dat"))
	src := fmt.Sprintf(`
10 OPEN FILE 1,"%s",WRITE
20 a$:="Ada"
30 n#:=7
40 PRINT FILE 1: a$, n#
50 PRINT FILE 1: USING "##": 3
60 CLOSE FILE 1
70 OPEN FILE 1,"%s",READ
80 INPUT FILE 1: a$, n#
90 PRINT a$, " ", n#
100 INPUT FILE 1: t$
110 PRINT t$
120 CLOSE FILE 1
130 OPEN FILE 1,"%s",APPEND
140 b$:="Bob"
150 PRINT FILE 1: b$
160 CLOSE FILE 1
170 OPEN FILE 1,"%s",READ
180 INPUT FILE 1: a$, n#
190 INPUT FILE 1: t$
200 INPUT FILE 1: b$
210 PRINT b$
220 CLOSE FILE 1
230 OPEN FILE 2,"%s",RANDOM 32
240 WRITE FILE 2,2: b$
250 WRITE FILE 2,1: a$, n#
260 CLOSE FILE 2
270 OPEN FILE 2,"%s",RANDOM 32 READONLY
280 READ FILE 2,1: a$, n#
290 READ FILE 2,2: c$
300 PRINT c$
310 PRINT a$, " ", n#
320 CLOSE
`, seq, seq, seq, seq, rnd, rnd)
	mustRun(t, src, "Ada 7\n 3\nBob\nBob\nAda 7\n")

	body, err := os.ReadFile(filepath.Join(dir, "seq.dat"))
	require.NoError(t, err)
	assert.Equal(t, "Ada\n7\n 3\nBob\n", string(body))

	env := NewEnv()
	t.Cleanup(env.CloseFiles)
	run := func(text string) error {
		lines, err := program.ParseSource(text)
		require.NoError(t, err)
		p := program.New()
		p.SetLines(lines)
		return Run(p, env, &bytes.Buffer{})
	}
	err = run(fmt.Sprintf("10 OPEN FILE 1,\"%s\",APPEND\n", filepath.ToSlash(filepath.Join(dir, "missing.dat"))))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nicht gefunden")

	err = run(fmt.Sprintf("10 OPEN FILE 1,\"%s\",READ\n20 READ FILE 1,1: a$\n", seq))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nur bei RANDOM")

	err = run(fmt.Sprintf("10 OPEN FILE 1,\"%s\",RANDOM 4\n20 s$:=\"too-long\"\n30 WRITE FILE 1: s$\n", rnd))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Datensatznummer erwartet")

	err = run(fmt.Sprintf("10 OPEN FILE 1,\"%s\",RANDOM 4\n20 s$:=\"too-long\"\n30 WRITE FILE 1,1: s$\n", rnd))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Datensatz zu lang")

	err = run(fmt.Sprintf("10 OPEN FILE 1,\"%s\",RANDOM 32 READONLY\n20 WRITE FILE 1,1: s$\n30 s$:=\"x\"\n", rnd))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nur zum Lesen")
}

func TestFileModesExample(t *testing.T) {
	wd, err := os.Getwd()
	require.NoError(t, err)
	dir := t.TempDir()
	t.Cleanup(func() { _ = os.Chdir(wd) })
	require.NoError(t, os.Chdir(dir))
	lines, err := program.ParseFile(filepath.Join(wd, "../../examples/files.cml"))
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	var buf bytes.Buffer
	require.NoError(t, Run(p, NewEnv(), &buf))
	assert.Equal(t, "Ada 7\nAda 7\nBob\nBob\nAda 7\n", buf.String())
}

func TestFileExample(t *testing.T) {
	wd, err := os.Getwd()
	require.NoError(t, err)
	dir := t.TempDir()
	t.Cleanup(func() { _ = os.Chdir(wd) })
	require.NoError(t, os.Chdir(dir))
	lines, err := program.ParseFile(filepath.Join(wd, "../../examples/file.cml"))
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	var buf bytes.Buffer
	require.NoError(t, Run(p, NewEnv(), &buf))
	assert.Equal(t, "Ada 7\n", buf.String())
	_, err = os.Stat(filepath.Join(dir, "names.dat"))
	require.NoError(t, err)
}
