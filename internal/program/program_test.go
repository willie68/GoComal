package program

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClassifyStoreDeleteDirect(t *testing.T) {
	c, err := Classify("  10 PRINT 1")
	require.NoError(t, err)
	assert.Equal(t, KindStore, c.Kind)
	assert.Equal(t, 10, c.Number)
	assert.Equal(t, "10 PRINT 1", c.Source)
	require.Len(t, c.Tokens, 2)

	c, err = Classify("10 // nur Kommentar")
	require.NoError(t, err)
	assert.Equal(t, KindStore, c.Kind)
	assert.Empty(t, c.Tokens)

	c, err = Classify("20")
	require.NoError(t, err)
	assert.Equal(t, KindDelete, c.Kind)
	assert.Equal(t, 20, c.Number)

	c, err = Classify("PRINT 1")
	require.NoError(t, err)
	assert.Equal(t, KindDirect, c.Kind)

	c, err = Classify("   // x")
	require.NoError(t, err)
	assert.Equal(t, KindEmpty, c.Kind)

	_, err = Classify("10000 PRINT 1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Zeilennummer")
}

func TestProgramOrderAndReplace(t *testing.T) {
	p := New()
	p.Set(20, "20 PRINT 2")
	p.Set(10, "10 PRINT 1")
	p.Set(20, "20 PRINT 20")
	assert.Equal(t, "10 PRINT 1\n20 PRINT 20", p.List())
	p.Delete(10)
	assert.Equal(t, "20 PRINT 20", p.List())
	p.Clear()
	assert.Equal(t, "", p.List())
}

func TestParseSource(t *testing.T) {
	lines, err := ParseSource("\n20 PRINT 2\n10 PRINT 1\n10 PRINT \"a\"\n\n")
	require.NoError(t, err)
	require.Len(t, lines, 2)
	assert.Equal(t, 10, lines[0].Number)
	assert.Equal(t, `10 PRINT "a"`, lines[0].Source)
	assert.Equal(t, 20, lines[1].Number)

	_, err = ParseSource("PRINT 1\n")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Zeilennummer fehlt")
}

func TestDeleteRangeAndRenumber(t *testing.T) {
	p := New()
	p.Set(10, "10 PRINT 1")
	p.Set(20, "20 PRINT 2")
	p.Set(30, "30 PRINT 3")
	p.DeleteRange(20, 30)
	assert.Equal(t, "10 PRINT 1", p.List())

	p.Set(40, "0040 PRINT 4")
	require.NoError(t, p.Renumber(100, 10))
	assert.Equal(t, "100 PRINT 1\n110 PRINT 4", p.List())

	err := p.Renumber(9990, 20)
	require.Error(t, err)
	assert.Equal(t, "100 PRINT 1\n110 PRINT 4", p.List())
}

func TestBinaryRoundTrip(t *testing.T) {
	lines := []Line{
		{Number: 10, Source: `10 print "a" // hi`},
		{Number: 20, Source: "20 name$=\"World\""},
	}
	b, err := EncodeBinary(lines)
	require.NoError(t, err)
	got, err := DecodeBinary(b)
	require.NoError(t, err)
	assert.Equal(t, lines, got)

	_, err = DecodeBinary([]byte("TEXT"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "keine ccml-Datei")

	bad := append([]byte{}, b[:len(b)-1]...)
	_, err = DecodeBinary(bad)
	require.Error(t, err)

	assert.True(t, IsBinaryPath("prog.ccml"))
	assert.True(t, IsBinaryPath("PROG.CCML"))
	assert.False(t, IsBinaryPath("prog.cml"))
}

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "p.cml")
	require.NoError(t, os.WriteFile(path, []byte("10 PRINT 1\r\n20 PRINT 2\r\n"), 0o644))
	lines, err := ParseFile(path)
	require.NoError(t, err)
	assert.Equal(t, []int{10, 20}, []int{lines[0].Number, lines[1].Number})

	_, err = ParseFile(filepath.Join(dir, "fehlt.cml"))
	require.Error(t, err)
}
