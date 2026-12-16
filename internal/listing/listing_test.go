package listing

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willie68/gocomal/internal/program"
)

func TestFormatLoop(t *testing.T) {
	lines, err := program.ParseSource("10 LOOP\n20 PRINT 1\n30 ENDLOOP\n")
	assert.NoError(t, err)
	assert.Equal(t, "0010 LOOP\n0020   PRINT 1\n0030 ENDLOOP", Format(lines))
}

func TestExternalIsSingleLine(t *testing.T) {
	lines, err := program.ParseSource(`
10 PROC p EXTERNAL "p.cml"
20 PROC outer
30 FUNC f(n) DYNAMIC EXTERNAL "f.cml"
40 PRINT f(1)
50 ENDPROC
60 PRINT 2
`)
	assert.NoError(t, err)
	assert.Equal(t, `0010 PROC p EXTERNAL "p.cml"
0020 PROC outer
0030   FUNC f(n) DYNAMIC EXTERNAL "f.cml"
0040   PRINT f(1)
0050 ENDPROC
0060 PRINT 2`, Format(lines))
	for name, want := range map[string][2]int{"P": {10, 10}, "OUTER": {20, 50}, "F": {30, 30}} {
		from, to, err := ProcSpan(lines, name)
		assert.NoError(t, err)
		assert.Equal(t, want, [2]int{from, to})
	}
}

func TestReadOnlyKeyword(t *testing.T) {
	lines, err := program.ParseSource(`10 open file 1,"x",random 32 read only; read only`)
	assert.NoError(t, err)
	assert.Equal(t, `0010 OPEN FILE 1, "x", RANDOM 32 READ ONLY;READ only`, Format(lines))
}

func TestListingAfterRenumber(t *testing.T) {
	p := program.New()
	p.Set(1, "  1 print mixedCase$ // Kommentar")
	p.Set(2, "2 // ohne Anweisung")
	assert.Equal(t, "0001 PRINT mixedCase$ // Kommentar\n0002 // ohne Anweisung", Format(p.Lines()))
	assert.NoError(t, p.Renumber(1234, 10))
	assert.Equal(t, "1234 PRINT mixedCase$ // Kommentar\n1244 // ohne Anweisung", Format(p.Lines()))
}

func TestFormatIndentsAndKeywords(t *testing.T) {
	lines, err := program.ParseSource(`
10 if a then
20 print a // inner
30 else
40 print b
50 endif
60 proc p
70 print 1
80 endproc p
90 if a then print a
100 for i#:=1 to 2 do
110 print i#
120 next
`)
	assert.NoError(t, err)
	got := Format(lines)
	assert.Equal(t, `0010 IF a THEN
0020   PRINT a // inner
0030 ELSE
0040   PRINT b
0050 ENDIF
0060 PROC p
0070   PRINT 1
0080 ENDPROC p
0090 IF a THEN PRINT a
0100 FOR i#:=1 TO 2 DO
0110   PRINT i#
0120 NEXT`, got)
}

func TestProcSpan(t *testing.T) {
	lines, err := program.ParseSource(`
10 PROC outer
20 PROC inner
30 PRINT 1
40 ENDPROC
50 ENDPROC
60 FUNC square(n)
70 RETURN n*n
80 ENDFUNC
`)
	assert.NoError(t, err)
	from, to, err := ProcSpan(lines, "INNER")
	assert.NoError(t, err)
	assert.Equal(t, 20, from)
	assert.Equal(t, 40, to)
	from, to, err = ProcSpan(lines, "SQUARE")
	assert.NoError(t, err)
	assert.Equal(t, 60, from)
	assert.Equal(t, 80, to)
	_, _, err = ProcSpan(lines, "FEHLT")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "keine PROC oder FUNC")
}
