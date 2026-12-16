package repl

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/willie68/gocomal/internal/runtime"
)

func session(t *testing.T) (*Session, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	return NewSession(&buf), &buf
}

func TestDirectAndProgram(t *testing.T) {
	s, buf := session(t)
	_, err := s.ExecuteLine("a:=2")
	require.NoError(t, err)
	_, err = s.ExecuteLine("PRINT a*3+1")
	require.NoError(t, err)
	assert.Equal(t, "7\n", buf.String())

	buf.Reset()
	_, err = s.ExecuteLine("10 PRINT \"old\"")
	require.NoError(t, err)
	_, err = s.ExecuteLine("20 PRINT a")
	require.NoError(t, err)
	_, err = s.ExecuteLine("LIST")
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "10 PRINT \"old\"")

	buf.Reset()
	_, err = s.ExecuteLine("10")
	require.NoError(t, err)
	_, err = s.ExecuteLine("LIST")
	require.NoError(t, err)
	assert.NotContains(t, buf.String(), "PRINT \"old\"")
	assert.Contains(t, buf.String(), "20 PRINT a")

	buf.Reset()
	_, err = s.ExecuteLine("RUN")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nicht definiert")
	assert.Equal(t, "", buf.String())
}

func TestRunFileExpression(t *testing.T) {
	s, buf := session(t)
	base := filepath.ToSlash(filepath.Join(t.TempDir(), "new program"))
	require.NoError(t, os.WriteFile(base+".cml", []byte("10 PRINT 42\n"), 0600))
	for _, cmd := range []string{
		`10 PRINT "old"`, `DIM prog$ OF 512`, `prog$:="` + base + `"`,
		`RUN prog$+".cml"`, `LIST`, `NEW`, `LOAD`, `RUN`,
		`SAVE "` + base + `.ccml"`, `NEW`, `RUN "` + base + `.ccml"`,
	} {
		_, err := s.ExecuteLine(cmd)
		require.NoError(t, err, cmd)
	}
	assert.Equal(t, "42\n0010 PRINT 42\n42\n42\n", buf.String())
	assert.Equal(t, base+".ccml", s.Program.LastFile)
}

func TestFailedRunPreservesContinuation(t *testing.T) {
	s, buf := session(t)
	dir := filepath.ToSlash(t.TempDir())
	for _, cmd := range []string{"10 n#:=7", "20 STOP", "30 PRINT n#", `SAVE "` + dir + `/old.cml"`, "RUN"} {
		_, err := s.ExecuteLine(cmd)
		require.NoError(t, err, cmd)
	}
	old := s.Program.List()
	for name, src := range map[string]string{"empty": "", "syntax": "10 a:=", "block": "10 IF 1 THEN"} {
		require.NoError(t, os.WriteFile(dir+"/"+name, []byte(src), 0600))
	}
	for _, cmd := range []string{`RUN ""`, "RUN 123", "10 RUN", `RUN "` + dir + `/missing"`, `RUN "` + dir + `/empty"`, `RUN "` + dir + `/syntax"`, `RUN "` + dir + `/block"`} {
		_, err := s.ExecuteLine(cmd)
		require.Error(t, err, cmd)
		assert.Equal(t, old, s.Program.List())
		assert.Equal(t, dir+"/old.cml", s.Program.LastFile)
	}
	_, err := s.ExecuteLine("CON")
	require.NoError(t, err)
	assert.Equal(t, "STOP\n7\n", buf.String())
}

func TestLoadRunExamples(t *testing.T) {
	s, buf := session(t)
	_, err := s.ExecuteLine(`LOAD "../../examples/hello.cml"`)
	require.NoError(t, err)
	_, err = s.ExecuteLine("RUN")
	require.NoError(t, err)
	assert.Equal(t, "Hello, World\n1\n2\n3\n", buf.String())

	buf.Reset()
	_, err = s.ExecuteLine("LOAD ../../examples/loop.cml")
	require.NoError(t, err)
	_, err = s.ExecuteLine("RUN")
	require.NoError(t, err)
	assert.Equal(t, "1\ntwo\n3\n", buf.String())

	_, err = s.ExecuteLine("PRINT name$")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nicht definiert")
	buf.Reset()
	_, err = s.ExecuteLine("PRINT n#")
	require.NoError(t, err)
	assert.Equal(t, "3\n", buf.String())
}

func TestLoadAndRunMethods(t *testing.T) {
	s, buf := session(t)
	require.NoError(t, s.Load("../../examples/hello.cml"))
	require.NoError(t, s.Run())
	assert.Equal(t, "Hello, World\n1\n2\n3\n", buf.String())
}

func TestLoadKeepsProgramOnSyntaxError(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.cml")
	require.NoError(t, os.WriteFile(bad, []byte("10 PRINT \"ok\"\n20 PRINT\n30 THIS DOES NOT WORK\n"), 0o644))

	s, buf := session(t)
	_, err := s.ExecuteLine(`10 PRINT "old"`)
	require.NoError(t, err)
	_, err = s.ExecuteLine("LOAD " + bad)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Syntaxfehler in 30")

	buf.Reset()
	_, err = s.ExecuteLine("LIST")
	require.NoError(t, err)
	assert.Equal(t, "0010 PRINT \"old\"\n", buf.String())
}

func TestLoadAndEnterValidateBeforeChangingProgram(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.cml")
	require.NoError(t, os.WriteFile(bad, []byte("10 PRINT 0\n50 x:="), 0600))
	s, buf := session(t)
	for _, cmd := range []string{"10 STOP", "20 PRINT 42", "RUN"} {
		_, err := s.ExecuteLine(cmd)
		require.NoError(t, err)
	}
	for _, cmd := range []string{"LOAD ", "ENTER "} {
		_, err := s.ExecuteLine(cmd + bad)
		require.ErrorContains(t, err, "Syntaxfehler in 50")
		require.Equal(t, "10 STOP\n20 PRINT 42", s.Program.List())
	}
	_, err := s.ExecuteLine("CON")
	require.NoError(t, err)
	require.Equal(t, "STOP\n42\n", buf.String())

	// Beim Laden darf noch ein Blockende fehlen.
	require.NoError(t, os.WriteFile(bad, []byte("10 IF 1 THEN\n20 PRINT 2"), 0600))
	require.NoError(t, s.Load(bad))
	require.ErrorContains(t, s.Scan(), "ENDIF")
	_, err = s.ExecuteLine("30 ENDIF")
	require.NoError(t, err)
	require.NoError(t, s.Scan())
	require.NoError(t, s.Run())
	require.Equal(t, "STOP\n42\n2\n", buf.String())
}

func TestSaveDelRenumScan(t *testing.T) {
	s, buf := session(t)
	_, err := s.ExecuteLine("10 if a then")
	require.NoError(t, err)
	_, err = s.ExecuteLine("20 print a")
	require.NoError(t, err)
	_, err = s.ExecuteLine("30 endif")
	require.NoError(t, err)
	_, err = s.ExecuteLine("SCAN")
	require.NoError(t, err)

	_, err = s.ExecuteLine("30")
	require.NoError(t, err)
	_, err = s.ExecuteLine("SCAN")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ENDIF")

	_, err = s.ExecuteLine("30 endif")
	require.NoError(t, err)
	_, err = s.ExecuteLine("RENUM 100,10")
	require.NoError(t, err)
	buf.Reset()
	_, err = s.ExecuteLine("LIST")
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "0100 IF a THEN")
	assert.Contains(t, buf.String(), "0110   PRINT a")
	assert.Contains(t, buf.String(), "0120 ENDIF")

	dir := t.TempDir()
	path := filepath.Join(dir, "p.cml")
	_, err = s.ExecuteLine("SAVE " + path)
	require.NoError(t, err)

	binPath := filepath.Join(dir, "p.ccml")
	_, err = s.ExecuteLine("SAVE " + binPath)
	require.NoError(t, err)
	raw, err := os.ReadFile(binPath)
	require.NoError(t, err)
	assert.Equal(t, "CCML", string(raw[:4]))

	sBin, bufBin := session(t)
	_, err = sBin.ExecuteLine("LOAD " + binPath)
	require.NoError(t, err)
	bufBin.Reset()
	_, err = sBin.ExecuteLine("LIST")
	require.NoError(t, err)
	assert.Contains(t, bufBin.String(), "0100 IF a THEN")
	assert.Contains(t, bufBin.String(), "0110   PRINT a")

	s2, buf2 := session(t)
	_, err = s2.ExecuteLine("LOAD " + path)
	require.NoError(t, err)
	_, err = s2.ExecuteLine("DEL -110")
	require.NoError(t, err)
	buf2.Reset()
	_, err = s2.ExecuteLine("LIST")
	require.NoError(t, err)
	assert.Equal(t, "0120 ENDIF\n", buf2.String())
}

func TestListRangeAndAuto(t *testing.T) {
	s, buf := session(t)
	for _, ln := range []string{
		"10 FOR i#:=1 TO 2 DO",
		"20 PRINT i#",
		"30 ENDFOR",
	} {
		_, err := s.ExecuteLine(ln)
		require.NoError(t, err)
	}
	buf.Reset()
	_, err := s.ExecuteLine("LIST 20")
	require.NoError(t, err)
	assert.Equal(t, "0020   PRINT i#\n", buf.String())

	buf.Reset()
	_, err = s.ExecuteLine("LIST -20")
	require.NoError(t, err)
	assert.Equal(t, "0010 FOR i#:=1 TO 2 DO\n0020   PRINT i#\n", buf.String())

	buf.Reset()
	_, err = s.ExecuteLine("LIST 20-")
	require.NoError(t, err)
	assert.Equal(t, "0020   PRINT i#\n0030 ENDFOR\n", buf.String())

	_, err = s.ExecuteLine("LIST 30-10")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Bereich leer")

	buf.Reset()
	_, err = s.ExecuteLine("LIST 40-50")
	require.NoError(t, err)
	assert.Equal(t, "", buf.String())

	_, err = s.ExecuteLine("AUTO 100,5")
	require.NoError(t, err)
	assert.Equal(t, "100 ", s.Prompt(">"))
	_, err = s.ExecuteLine("PRINT 1")
	require.NoError(t, err)
	assert.Equal(t, "105 ", s.Prompt(">"))
	_, err = s.ExecuteLine("20 PRINT 9")
	require.NoError(t, err)
	assert.Equal(t, "105 ", s.Prompt(">"))
	_, err = s.ExecuteLine("DAS GEHT NICHT")
	require.Error(t, err)
	assert.Equal(t, "105 ", s.Prompt(">"))
	_, err = s.ExecuteLine("PRINT 2")
	require.NoError(t, err)
	_, err = s.ExecuteLine("")
	require.NoError(t, err)
	assert.Equal(t, ">", s.Prompt(">"))

	buf.Reset()
	_, err = s.ExecuteLine("LIST 100-")
	require.NoError(t, err)
	assert.Equal(t, "0100 PRINT 1\n0105 PRINT 2\n", buf.String())
	buf.Reset()
	_, err = s.ExecuteLine("LIST 20")
	require.NoError(t, err)
	assert.Equal(t, "0020   PRINT 9\n", buf.String())
}

func TestListProcAndFile(t *testing.T) {
	s, buf := session(t)
	for _, ln := range []string{
		"10 PRINT 1",
		"20 PROC greet(name$)",
		"30 PRINT name$",
		"40 PROC inner",
		"50 PRINT 2",
		"60 ENDPROC",
		"70 ENDPROC greet",
		"80 FUNC square(n)",
		"90 RETURN n*n",
		"100 ENDFUNC",
	} {
		_, err := s.ExecuteLine(ln)
		require.NoError(t, err)
	}
	buf.Reset()
	_, err := s.ExecuteLine("LIST greet")
	require.NoError(t, err)
	assert.Equal(t, "0020 PROC greet(name$)\n0030   PRINT name$\n0040   PROC inner\n0050     PRINT 2\n0060   ENDPROC\n0070 ENDPROC greet\n", buf.String())

	buf.Reset()
	_, err = s.ExecuteLine("LIST inner")
	require.NoError(t, err)
	assert.Equal(t, "0040   PROC inner\n0050     PRINT 2\n0060   ENDPROC\n", buf.String())

	_, err = s.ExecuteLine("LIST fehlt")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "keine PROC oder FUNC")

	dir := t.TempDir()
	path := filepath.Join(dir, "teil.cml")
	buf.Reset()
	_, err = s.ExecuteLine(`LIST square,"` + path + `"`)
	require.NoError(t, err)
	assert.Equal(t, "", buf.String())
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "0080 FUNC square(n)\n0090   RETURN n * n\n0100 ENDFUNC\n", string(got))

	all := filepath.Join(dir, "alles.cml")
	_, err = s.ExecuteLine(`LIST 10-10,"` + all + `"`)
	require.NoError(t, err)
	got, err = os.ReadFile(all)
	require.NoError(t, err)
	assert.Equal(t, "0010 PRINT 1\n", string(got))

	_, err = s.ExecuteLine(`LIST ""`)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Dateiname fehlt")
}

func TestLoadDeviceNumberAndCommands(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "t.cml")
	require.NoError(t, os.WriteFile(path, []byte("10 PRINT 1\n"), 0o644))

	s, buf := session(t)
	_, err := s.ExecuteLine(`LOAD "` + path + `", 8`)
	require.NoError(t, err)
	_, err = s.ExecuteLine("RUN")
	require.NoError(t, err)
	assert.Equal(t, "1\n", buf.String())

	_, err = s.ExecuteLine("NEW")
	require.NoError(t, err)
	_, err = s.ExecuteLine("RUN")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Kein Programm")

	quit, err := s.ExecuteLine("EXIT")
	require.NoError(t, err)
	assert.True(t, quit)

	_, err = s.ExecuteLine("LOAD")
	require.NoError(t, err)
	buf.Reset()
	_, err = s.ExecuteLine("RUN")
	require.NoError(t, err)
	assert.Equal(t, "1\n", buf.String())

	fresh, _ := session(t)
	_, err = fresh.ExecuteLine("LOAD")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Dateiname fehlt")
	_, err = fresh.ExecuteLine("SAVE")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Dateiname fehlt")
}

func TestEnv(t *testing.T) {
	s, buf := session(t)
	_, err := s.ExecuteLine("10 PRINT \"main\"")
	require.NoError(t, err)
	_, err = s.ExecuteLine("ENV other")
	require.NoError(t, err)
	_, err = s.ExecuteLine("10 PRINT \"other\"")
	require.NoError(t, err)
	buf.Reset()
	_, err = s.ExecuteLine("RUN")
	require.NoError(t, err)
	assert.Equal(t, "other\n", buf.String())
	_, err = s.ExecuteLine("ENV main")
	require.NoError(t, err)
	buf.Reset()
	_, err = s.ExecuteLine("RUN")
	require.NoError(t, err)
	assert.Equal(t, "main\n", buf.String())
	buf.Reset()
	_, err = s.ExecuteLine("ENV")
	require.NoError(t, err)
	assert.Equal(t, "* MAIN\n  OTHER\n", buf.String())
}

func TestQuitRenumberEditAndListStop(t *testing.T) {
	s, _ := session(t)
	quit, err := s.ExecuteLine("QUIT")
	require.NoError(t, err)
	assert.True(t, quit)

	s, buf := session(t)
	for _, ln := range []string{"10 PRINT 1", "20 PRINT 2", "30 PRINT 3"} {
		_, err := s.ExecuteLine(ln)
		require.NoError(t, err)
	}
	_, err = s.ExecuteLine("RENUMBER 100,10")
	require.NoError(t, err)
	buf.Reset()
	_, err = s.ExecuteLine("LIST")
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "0100 PRINT 1")
	assert.Contains(t, buf.String(), "0110 PRINT 2")

	_, err = s.ExecuteLine("10 QUIT")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nur im Direktmodus")

	s.In = strings.NewReader("110 PRINT 9\n\n")
	_, err = s.ExecuteLine("EDIT 110-120")
	require.NoError(t, err)
	buf.Reset()
	_, err = s.ExecuteLine("LIST 110-")
	require.NoError(t, err)
	assert.Equal(t, "0110 PRINT 9\n0120 PRINT 3\n", buf.String())

	s.In = strings.NewReader("120\n")
	_, err = s.ExecuteLine("EDIT 120")
	require.NoError(t, err)
	buf.Reset()
	_, err = s.ExecuteLine("LIST")
	require.NoError(t, err)
	assert.NotContains(t, buf.String(), "0120")

	out := &stopWriter{}
	s.Out = out
	_, err = s.ExecuteLine("LIST")
	require.NoError(t, err)
	assert.Contains(t, out.String(), "STOP")
	assert.NotContains(t, out.String(), "0110")
}

type stopWriter struct {
	bytes.Buffer
	hits int
}

func (w *stopWriter) Write(p []byte) (int, error) {
	n, err := w.Buffer.Write(p)
	w.hits++
	if w.hits == 1 {
		runtime.RequestEscape()
	}
	return n, err
}

func TestEnterSaveAndDelete(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.cml")
	extra := filepath.Join(dir, "extra.cml")
	require.NoError(t, os.WriteFile(base, []byte("10 PRINT \"a\"\n20 PRINT \"b\"\n"), 0o644))
	require.NoError(t, os.WriteFile(extra, []byte("20 PRINT \"c\"\n30 PRINT \"d\"\n"), 0o644))

	s, buf := session(t)
	_, err := s.ExecuteLine(`LOAD "` + base + `"`)
	require.NoError(t, err)
	_, err = s.ExecuteLine(`ENTER "` + extra + `"`)
	require.NoError(t, err)
	_, err = s.ExecuteLine("RUN")
	require.NoError(t, err)
	assert.Equal(t, "a\nc\nd\n", buf.String())

	_, err = s.ExecuteLine("10 PRINT \"z\"")
	require.NoError(t, err)
	_, err = s.ExecuteLine("SAVE")
	require.NoError(t, err)
	again, buf2 := session(t)
	_, err = again.ExecuteLine(`LOAD "` + base + `"`)
	require.NoError(t, err)
	_, err = again.ExecuteLine("RUN")
	require.NoError(t, err)
	assert.Equal(t, "z\nc\nd\n", buf2.String())

	_, err = s.ExecuteLine("DELETE 30")
	require.NoError(t, err)
	buf.Reset()
	_, err = s.ExecuteLine("RUN")
	require.NoError(t, err)
	assert.Equal(t, "z\nc\n", buf.String())
}
