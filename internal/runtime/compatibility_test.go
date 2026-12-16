package runtime

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/willie68/gocomal/internal/program"
)

func TestRunSwitchesFromProcedure(t *testing.T) {
	dir := t.TempDir()
	next := filepath.ToSlash(filepath.Join(dir, "next.cml"))
	final := filepath.ToSlash(filepath.Join(dir, "final.cml"))
	require.NoError(t, os.WriteFile(next, []byte(`10 PRINT "next"
20 STOP
30 RUN "`+final+`"
40 PRINT "wrong"`), 0600))
	require.NoError(t, os.WriteFile(final, []byte(`10 DATA 42
20 READ n#
30 PRINT n#`), 0600))
	lines, err := program.ParseSource(fmt.Sprintf(`10 old:=1
20 TRAP
30 switchprog
40 HANDLER
50 PRINT "wrong handler"
60 ENDTRAP
70 PRINT "wrong caller"
80 PROC switchprog
90 RUN "%s"+"next.cml"; PRINT "wrong proc"
100 ENDPROC`, filepath.ToSlash(dir)+"/"))
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	env := NewEnv()
	var buf bytes.Buffer
	require.NoError(t, Run(p, env, &buf))
	require.Equal(t, next, p.LastFile)
	require.Equal(t, "next\nSTOP\n", buf.String())
	_, err = env.Get("OLD")
	require.Error(t, err)
	require.NoError(t, Continue(env, &buf, nil))
	require.Equal(t, final, p.LastFile)
	require.Equal(t, "next\nSTOP\n42\n", buf.String())
	require.Error(t, Continue(env, &buf, nil))
}

func TestRunKeepsBufferedInput(t *testing.T) {
	path := filepath.ToSlash(filepath.Join(t.TempDir(), "input.cml"))
	lines, err := program.ParseSource(`10 INPUT a$
20 RUN "` + path + `"`)
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	require.NoError(t, Scan(p)) // SCAN darf die noch fehlende Datei nicht öffnen.
	require.NoError(t, os.WriteFile(path, []byte("10 INPUT b$\n20 PRINT b$"), 0600))
	var buf bytes.Buffer
	require.NoError(t, RunInput(p, NewEnv(), &buf, bytes.NewBufferString("first\nsecond\n")))
	require.Contains(t, buf.String(), "second\n")
}

func TestRunLoadErrorIsTrappable(t *testing.T) {
	path := filepath.ToSlash(filepath.Join(t.TempDir(), "missing.cml"))
	mustRun(t, `10 n#:=7
20 TRAP
30 RUN "`+path+`"
40 HANDLER
50 PRINT ERRLINE;n#
60 ENDTRAP
70 PRINT "old"`, "30 7\nold\n")
}

func TestSubstringExpressions(t *testing.T) {
	mustRun(t, `10 DIM a$(2,2) OF 8
20 a$(1,2):="aöüß"
30 a$(1,2)(2:3):="xy"
40 PRINT a$(1,2)(2:)
50 PRINT (a$(1,2)+"z")(:4)(3:4)
60 only:=3
70 PRINT -2↑2*only
`, "xyß\nyß\n-12\n")
	for _, expr := range []string{"a$(1,2)(1:9)", "a$(1,3)(1:1)", "12(1:2)"} {
		_, err := runSrc(t, "10 DIM a$(2,2) OF 8\n20 PRINT "+expr)
		require.Error(t, err, expr)
	}
}

func TestIndexedForContinue(t *testing.T) {
	lines, err := program.ParseSource(`10 DIM a#(2,2)
20 i#:=1
30 FOR a#(i#,2):=1 TO 3 STEP 2
40 PRINT a#(1,2)
50 i#:=2
60 IF a#(1,2)=1 THEN STOP
70 ENDFOR a#(i#,2)
80 PRINT a#(1,2);a#(2,2)
`)
	require.NoError(t, err)
	p := program.New()
	p.SetLines(lines)
	env := NewEnv()
	var buf bytes.Buffer
	require.NoError(t, Run(p, env, &buf))
	require.Equal(t, "1\nSTOP\n", buf.String())
	require.NoError(t, Continue(env, &buf, nil))
	require.Equal(t, "1\nSTOP\n3\n5 0\n", buf.String())
}

func TestIndexedForBounds(t *testing.T) {
	mustRun(t, `10 DIM a(2)
20 FOR a(1):=1 TO 2 STEP 0.5 DO PRINT a(1)
30 FOR a(2):=4 TO 1
40 PRINT "wrong"
50 NEXT
60 PRINT a(2)
`, "1\n1.5\n2\n4\n")
	for _, body := range []string{
		"FOR a#(1):=1 TO 2\n30 NEXT a#(2)",
		"FOR a#(3):=1 TO 2 PRINT 1",
		"FOR a#(1):=1 TO 2 STEP 0 PRINT 1",
		"FOR a#():=1 TO 2 PRINT 1",
		"FOR a$(1):=1 TO 2 PRINT 1",
	} {
		_, err := runSrc(t, "10 DIM a#(2)\n20 "+body)
		require.Error(t, err, body)
	}
}
