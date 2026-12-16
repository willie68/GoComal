package tokenizer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func toks(t *testing.T, src string) []Token {
	t.Helper()
	got, err := Tokenize(src)
	require.NoError(t, err)
	return got
}

func kinds(ts []Token) []Kind {
	out := make([]Kind, len(ts))
	for i, tok := range ts {
		out[i] = tok.Kind
	}
	return out
}

func texts(ts []Token) []string {
	out := make([]string, len(ts))
	for i, tok := range ts {
		out[i] = tok.Text
	}
	return out
}

func TestTokenizeKeywordsAndLoad(t *testing.T) {
	got := toks(t, `load "test.sym", 8`)
	assert.Equal(t, []Kind{Load, Str, Comma, Num}, kinds(got))
	assert.Equal(t, []string{"LOAD", "test.sym", ",", "8"}, texts(got))

	got = toks(t, `load "test.sym"`)
	assert.Equal(t, []Kind{Load, Str}, kinds(got))
	assert.Equal(t, []string{"LOAD", "test.sym"}, texts(got))

	got = toks(t, "NEW")
	assert.Equal(t, []Token{{New, "NEW", 1}}, got)
	got = toks(t, "MEW")
	assert.Equal(t, []Token{{Ident, "MEW", 1}}, got)
}

func TestTokenizeExitAndSigns(t *testing.T) {
	assert.Equal(t, []Kind{Exit}, kinds(toks(t, "exit")))
	assert.Equal(t, []Kind{Exit, Minus, Num}, kinds(toks(t, "exit -1")))
	assert.Equal(t, []string{"EXIT", "-", "1"}, texts(toks(t, "exit -1")))
	assert.Equal(t, []Kind{Exit, Comma, Minus, Num}, kinds(toks(t, "exit ,-1")))
	assert.Equal(t, []Kind{File, Num}, kinds(toks(t, "# 1")))
	assert.Equal(t, []string{"#", "1"}, texts(toks(t, "# 1")))
	assert.Equal(t, []Kind{Ident}, kinds(toks(t, "a#")))
	assert.Equal(t, []Kind{Quit}, kinds(toks(t, "quit")))
	assert.Equal(t, []Kind{Renumber}, kinds(toks(t, "renumber")))
	assert.Equal(t, []Kind{Trace, Ident}, kinds(toks(t, "trace on")))
}

func TestTokenizeRealLines(t *testing.T) {
	got := toks(t, "10 a:=1")
	assert.Equal(t, []Kind{Num, Ident, Assign, Num}, kinds(got))
	assert.Equal(t, []string{"10", "A", ":=", "1"}, texts(got))

	got = toks(t, `PRINT "Hello World"`)
	assert.Equal(t, []Kind{Print, Str}, kinds(got))
	assert.Equal(t, "Hello World", got[1].Text)

	got = toks(t, "IF a<=b THEN PRINT a")
	assert.Equal(t, []Kind{If, Ident, Le, Ident, Then, Print, Ident}, kinds(got))

	got = toks(t, "10 PRINT 1 // x")
	assert.Equal(t, []Kind{Num, Print, Num}, kinds(got))

	got = toks(t, `PRINT "a//b"`)
	assert.Equal(t, "a//b", got[1].Text)

	got = toks(t, `PRINT "say ""hi"""`)
	assert.Equal(t, `say "hi"`, got[1].Text)

	got = toks(t, "name$:="+"\"World\"")
	assert.Equal(t, []Kind{Ident, Assign, Str}, kinds(got))
	assert.Equal(t, "NAME$", got[0].Text)

	got = toks(t, "FOR i#:=1 TO 3 DO")
	assert.Equal(t, []Kind{For, Ident, Assign, Num, To, Num, Do}, kinds(got))
	assert.Equal(t, "I#", got[1].Text)

	assert.Equal(t, []Kind{Num}, kinds(toks(t, ".5")))
	assert.Equal(t, "2.5E-2", toks(t, "2.5E-2")[0].Text)
	assert.Equal(t, []Kind{Ident, AssignPlus, Num}, kinds(toks(t, "a:+1")))
	assert.Equal(t, []Kind{Ident, AssignMinus, Num}, kinds(toks(t, "k:-2")))
	assert.Equal(t, []Kind{Eor, Ln, Pi, Spc}, kinds(toks(t, "EOR LN PI SPC$")))
	assert.Equal(t, []Kind{Power}, kinds(toks(t, "↑")))
	assert.Equal(t, []Kind{Ne, Ge}, kinds(toks(t, "<>>=")))
}

func TestTokenizeColumnAndCommentOnly(t *testing.T) {
	got := toks(t, "  PRINT")
	require.Len(t, got, 1)
	assert.Equal(t, 3, got[0].Column)

	got, err := Tokenize("   // nur kommentar")
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestTokenizeErrors(t *testing.T) {
	_, err := Tokenize(`PRINT "offen`)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nicht abgeschlossen")

	_, err = Tokenize("1E")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ungültige Zahl")

	_, err = Tokenize("a$ ?")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unerwartetes Zeichen")
}

func TestIsLineNumber(t *testing.T) {
	n, ok, bad := IsLineNumber(Token{Num, "0010", 1})
	assert.True(t, ok)
	assert.False(t, bad)
	assert.Equal(t, 10, n)

	_, ok, bad = IsLineNumber(Token{Num, "0", 1})
	assert.False(t, ok)
	assert.True(t, bad)

	_, ok, bad = IsLineNumber(Token{Num, "10000", 1})
	assert.False(t, ok)
	assert.True(t, bad)

	_, ok, bad = IsLineNumber(Token{Num, "1.5", 1})
	assert.False(t, ok)
	assert.False(t, bad)
}
