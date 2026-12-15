package repl

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Dateiname fehlt")
}
