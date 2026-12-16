package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/willie68/gocomal/internal/parser"
)

func TestFileStreamLookahead(t *testing.T) {
	path := filepath.ToSlash(filepath.Join(t.TempDir(), "seq.dat"))
	require.NoError(t, os.WriteFile(path, []byte("\r\nAda\r\n\n42"), 0o600))
	mustRun(t, fmt.Sprintf(`
10 OPEN FILE 1,"%s",READ
20 WHILE NOT EOF(1) DO
30   PRINT EOF(1), EOF(1)
40   INPUT FILE 1: s$
50   PRINT "[", s$, "]"
60 ENDWHILE
70 PRINT EOF(1), EOF(1)
80 CLOSE
`, path), "00\n[]\n00\n[Ada]\n00\n[]\n00\n[42]\n11\n")
}

func TestFileStreamWriteAppendEOF(t *testing.T) {
	path := filepath.ToSlash(filepath.Join(t.TempDir(), "seq.dat"))
	require.NoError(t, os.WriteFile(path, []byte("alter Inhalt"), 0o600))
	mustRun(t, fmt.Sprintf(`
10 OPEN FILE 1,"%[1]s",WRITE
20 PRINT EOF(1)
30 OPEN FILE 2,"%[1]s",READ
40 PRINT EOF(2), EOF(2)
50 CLOSE FILE 2
60 a$:="A"
70 WRITE FILE 1: a$
80 PRINT EOF(1)
90 CLOSE FILE 1
100 OPEN FILE 1,"%[1]s",APPEND
110 PRINT EOF(1)
120 PRINT FILE 1: "B"
130 PRINT EOF(1)
140 CLOSE
`, path), "1\n11\n1\n1\n1\n")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "\"A\"\nB\n", string(data))
}

func TestFileStreamWriteChecksAllVariables(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seq.dat")
	f, err := openComal(path, &parser.OpenStmt{Mode: parser.OpenWrite}, 0)
	require.NoError(t, err)
	defer f.f.Close()
	m := &machine{env: NewEnv()}
	m.env.files = map[int]*comalFile{1: f}
	require.NoError(t, m.env.Set("A", Value{Kind: valInt, Int: 7}))
	err = m.doWriteFile(&parser.WriteStmt{
		File: &parser.NumberExpr{Int: 1},
		Vars: []parser.LValue{{Name: "A"}, {Name: "B"}},
	})
	require.EqualError(t, err, "Variable B ist nicht definiert")
	info, err := f.f.Stat()
	require.NoError(t, err)
	require.Zero(t, info.Size())
}

func TestFileStreamScannerError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "long.dat")
	require.NoError(t, os.WriteFile(path, []byte("ok\n"+strings.Repeat("x", 1<<20)), 0o600))
	// APPEND darf den vorhandenen Inhalt nicht einlesen oder eine zusätzliche Zeile einfügen.
	app, err := openComal(path, &parser.OpenStmt{Mode: parser.OpenAppend}, 0)
	require.NoError(t, err)
	err = app.store(0, []string{"Ende"})
	require.NoError(t, app.f.Close())
	require.NoError(t, err)
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.EqualValues(t, len("ok\n")+(1<<20)+len("Ende\n"), info.Size())

	// Erst das Lesen der zu langen Zeile schlägt fehl, auch bei EOF als erstem Zugriff.
	f, err := openComal(path, &parser.OpenStmt{Mode: parser.OpenRead}, 0)
	require.NoError(t, err)
	defer f.f.Close()
	line, err := f.takeLine()
	require.NoError(t, err)
	require.Equal(t, "ok", line)
	m := &machine{env: NewEnv()}
	m.env.files = map[int]*comalFile{1: f}
	_, err = m.builtinEof(Value{Kind: valInt, Int: 1})
	require.ErrorContains(t, err, "Datei "+path+":")
	require.ErrorContains(t, err, "token too long")
	_, err = f.takeLine()
	require.ErrorContains(t, err, "token too long")
}

func TestFileRandomDirectAccess(t *testing.T) {
	path := filepath.ToSlash(filepath.Join(t.TempDir(), "random.dat"))
	// Der vor dem ersten Schreiben geöffnete Leser muss die aktuellen Sätze sehen.
	mustRun(t, fmt.Sprintf(`
10 OPEN FILE 1,"%[1]s",RANDOM 8 WRITEONLY
20 OPEN FILE 2,"%[1]s",RANDOM 8 READONLY
30 PRINT EOF(1), EOF(2)
40 PRINT FILE 1,3: "1234567"
50 PRINT EOF(1), EOF(2)
60 INPUT FILE 2,3: s$
70 PRINT s$
80 PRINT FILE 1,3: "A", "", "B"
90 INPUT FILE 2,3: a$, b$, c$
100 PRINT a$, "[", b$, "]", c$
110 CLOSE
`, path), "11\n00\n1234567\nA[]B\n")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, strings.Repeat("\x00", 16)+"A\n\nB\n\x00\x00\x00", string(data))
}

func TestFileRandomBounds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "random.dat")
	const size = 16
	const last = maxFileBytes / size
	stmt := &parser.OpenStmt{Mode: parser.OpenRandom}
	f, err := openComal(path, stmt, size)
	require.NoError(t, err)
	defer f.f.Close()
	require.EqualError(t, f.startRead(1), "Dateiende")
	require.NoError(t, f.store(last, []string{"42"}))
	require.EqualError(t, f.store(last, []string{strings.Repeat("ä", size/2)}), "Datensatz zu lang")
	for _, rec := range []int{0, last + 1} {
		require.EqualError(t, f.startRead(rec), "Datensatznummer außerhalb")
		require.EqualError(t, f.store(rec, []string{"1"}), "Datensatznummer außerhalb")
	}
	info, err := f.f.Stat()
	require.NoError(t, err)
	require.EqualValues(t, maxFileBytes, info.Size())
	require.NoError(t, f.startRead(last-1))
	_, err = f.takeLine()
	require.EqualError(t, err, "Dateiende")
	require.NoError(t, f.startRead(last))
	line, err := f.takeLine()
	require.NoError(t, err)
	require.Equal(t, "42", line)
	_, err = f.takeLine()
	require.EqualError(t, err, "Dateiende")

	require.NoError(t, f.f.Truncate(maxFileBytes-1))
	require.EqualError(t, f.startRead(last), "Dateiende")
	_, err = openComal(path, stmt, size)
	require.EqualError(t, err, "Dateilänge passt nicht zur Satzlänge")
}
