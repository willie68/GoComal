package runtime

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/willie68/gocomal/internal/program"
)

func TestExitUnwindsBlocks(t *testing.T) {
	// Das benannte ENDFOR macht einen stehengebliebenen inneren FOR zum Fehler
	// statt zur Endlosschleife.
	for _, exit := range []string{"EXIT", "IF 1 THEN EXIT", "NULL; EXIT WHEN 1"} {
		t.Run(exit, func(t *testing.T) {
			mustRun(t, fmt.Sprintf(`
10 FOR i#:=1 TO 2
20   LOOP
30     FOR j#:=1 TO 2
40       %s
50     ENDFOR j#
60   ENDLOOP
70   PRINT i#;j#
80 ENDFOR i#
`, exit), "1 1\n2 1\n")
		})
	}
	// Ohne Zählernamen begrenzt n auch den fehlerhaften Ablauf.
	mustRun(t, `
10 n:=0
20 FOR i#:=1 TO 2
30   LOOP
40     FOR j#:=1 TO 2
50       EXIT
60     ENDFOR
70   ENDLOOP
80   n:+1
90   IF n>2 THEN END
100  PRINT i#;j#
110 ENDFOR
120 PRINT "fertig"
`, "1 1\n2 1\nfertig\n")
	lines, err := program.ParseSource(`
10 LOOP
20   CASE 1
30   WHEN 1
40     TRAP
50       EXIT
60     ENDTRAP
70   ENDCASE
80 ENDLOOP
90 STOP
`)
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	env := NewEnv()
	require.NoError(t, Run(p, env, nil))
	require.NotNil(t, env.cont)
	assert.Empty(t, env.cont.cases)
	assert.Empty(t, env.cont.traps)
}

func TestNestedHandlerPropagation(t *testing.T) {
	mustRun(t, `
10 TRAP
20   TRAP
30     PRINT 1/0
40   HANDLER
50     PRINT 2/0
60   ENDTRAP
70 HANDLER
80   PRINT "outer";ERRLINE
90 ENDTRAP
`, "outer 50\n")
	mustRun(t, `
10 TRAP
20   p
25   PRINT 1/0
30 HANDLER
40   PRINT ERRLINE
50 ENDTRAP
60 PROC p
70   TRAP
80     RETURN
90   ENDTRAP
100 ENDPROC
`, "25\n")
}

func TestHandlerAcrossCallsAndContinue(t *testing.T) {
	for _, pause := range []bool{false, true} {
		lines, err := program.ParseSource(`10 TRAP
20   outer
30 HANDLER
40   PRINT ERRLINE;ERRTEXT$
50 ENDTRAP
60 PRINT "done"
70 PROC outer
80   inner
90 ENDPROC
100 PROC inner
120   IF 1 THEN PRINT 1/0
130 ENDPROC`)
		require.NoError(t, err)
		p := program.New()
		p.SetLines(lines)
		if pause {
			p.Set(110, "110 STOP")
		}
		env := NewEnv()
		var buf bytes.Buffer
		require.NoError(t, Run(p, env, &buf))
		if pause {
			require.Equal(t, "STOP\n", buf.String())
			buf.Reset()
			require.NoError(t, Continue(env, &buf, nil))
		}
		require.Equal(t, "120 Division durch 0\ndone\n", buf.String())
	}
}

func TestRetryFromInlineSequence(t *testing.T) {
	mustRun(t, `10 a:=0
20 TRAP
30 PRINT 4/a
40 HANDLER
50 a:=2; IF 1 THEN RETRY; PRINT "wrong"
60 ENDTRAP
70 PRINT "done"`, "2\ndone\n")
}

func TestScanRejectsInvalidContexts(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"20 IMPORT x", "IMPORT"},
		{"20 PROC p\n30 GLOBAL x\n40 ENDPROC", "IMPORT"},
		{"20 PROC p\n30 IF 0 THEN RETURN 1\n40 ENDPROC", "Prozedur"},
		{"20 FUNC f\n30 RETURN\n40 ENDFUNC", "Rückgabewert"},
		{"20 NULL; RETURN", "RETURN"},
		{"20 IF 0 THEN RETRY", "RETRY"},
		{"20 TRAP\n30 RETRY\n40 HANDLER\n50 ENDTRAP", "RETRY"},
		{"20 IF 1 THEN ENDIF", "Strukturanweisung"},
		{"20 FOR i:=1 TO 2 DO LOOP", "Strukturanweisung"},
		{"20 WHILE 0 DO IF 1 THEN", "Strukturanweisung"},
	} {
		t.Run(tc.body, func(t *testing.T) {
			lines, err := program.ParseSource("10 PRINT 1\n" + tc.body)
			require.NoError(t, err)
			p := program.New()
			p.SetLines(lines)
			require.ErrorContains(t, Scan(p), tc.want)
			var out bytes.Buffer
			require.ErrorContains(t, Run(p, NewEnv(), &out), tc.want)
			assert.Empty(t, out.String())
		})
	}
}

func TestDefinitionScope(t *testing.T) {
	mustRun(t, `
10 x:=1
20 a
30 PRINT x
40 PROC a CLOSED
50   x:=2
60   b
70   c
80   d
90   PRINT x
100 ENDPROC
110 PROC b
120   x:+10
130 ENDPROC
140 PROC c CLOSED
150   IMPORT x
160   PRINT x
170 ENDPROC
180 PROC d CLOSED
190   IMPORT a:x
200   PRINT x
210 ENDPROC
`, "11\n2\n2\n11\n")
	_, err := runSrc(t, "10 inner\n20 PROC outer\n30 PROC inner\n40 ENDPROC\n50 ENDPROC\n")
	require.ErrorContains(t, err, "nicht definiert")
	// Der übergebene Prozedurparameter behält seine Definitionsumgebung.
	mustRun(t, `
10 outer
20 PROC outer CLOSED
30   x:=7
40   use(inner)
50   PROC inner
60     PRINT x
70   ENDPROC
80 ENDPROC
90 PROC use(PROC p) CLOSED
100  x:=99
110  p
120 ENDPROC
`, "7\n")
}

func TestDynamicExternalLifetime(t *testing.T) {
	path := filepath.ToSlash(filepath.Join(t.TempDir(), "say.cml"))
	write := func(body string) {
		t.Helper()
		require.NoError(t, os.WriteFile(path, []byte("10 PROC say\n"+body+"90 ENDPROC\n"), 0o644))
	}
	write("20 PRINT 1\n")
	header := fmt.Sprintf("10 PROC say DYNAMIC EXTERNAL \"%s\"\n", path)
	mustRun(t, header+"20 TRACE on\n30 say\n40 say\n50 PRINT 2\n",
		"30 say\n20 PRINT 1\n1\n40 say\n20 PRINT 1\n1\n50 PRINT 2\n2\n")

	// Die Moduladresse für EXIT bleibt lokal, DATA stammt aus dem Hauptprogramm.
	write("20 LOOP\n30 READ x\n40 IF x>0 THEN EXIT\n50 ENDLOOP\n60 PRINT x\n")
	mustRun(t, header+"20 DATA 7,8\n30 say\n40 say\n50 PRINT EOD\n", "7\n8\n1\n")

	write("20 STOP\n30 inner\n40 PROC inner\n50 PRINT 3\n60 ENDPROC\n")
	lines, err := program.ParseSource(header + "20 say\n30 say\n40 PRINT 5\n")
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	env := NewEnv()
	var out bytes.Buffer
	require.NoError(t, Run(p, env, &out))
	require.Equal(t, "STOP\n", out.String())
	write("20 PRINT 4\n")
	require.NoError(t, Continue(env, &out, nil))
	assert.Equal(t, "STOP\n3\n4\n5\n", out.String())

	// Nach CON muss ein Modulfehler weiterhin den äußeren Handler erreichen.
	write("20 TRAP\n30 PRINT 1/0\n40 HANDLER\n50 STOP\n60 PRINT 1/0\n70 ENDTRAP\n")
	lines, err = program.ParseSource(header + "20 TRAP\n30 say\n40 HANDLER\n50 PRINT ERRLINE\n60 ENDTRAP\n70 STOP\n")
	require.NoError(t, err)
	p.SetLines(lines)
	out.Reset()
	require.NoError(t, Run(p, env, &out))
	require.NoError(t, Continue(env, &out, nil))
	assert.Equal(t, "STOP\n60\nSTOP\n", out.String())
	require.NotNil(t, env.cont)
	assert.Len(t, env.cont.main.stmts, len(lines))
	assert.Empty(t, env.cont.modules)
	assert.Empty(t, env.cont.calls)
}
