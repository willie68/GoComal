package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/willie68/gocomal/internal/tokenizer"
)

func parse(t *testing.T, src string) Stmt {
	t.Helper()
	toks, err := tokenizer.Tokenize(src)
	require.NoError(t, err)
	st, err := Parse(toks)
	require.NoError(t, err)
	return st
}

func TestParseStatements(t *testing.T) {
	st := parse(t, "EXIT WHEN a=1")
	ex, ok := st.(*ExitStmt)
	require.True(t, ok)
	require.NotNil(t, ex.When)
	toks, err := tokenizer.Tokenize("LOOP; PRINT 1")
	require.NoError(t, err)
	_, err = Parse(toks)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "allein")

	st = parse(t, "a:=1")
	as, ok := st.(*AssignStmt)
	require.True(t, ok)
	assert.Equal(t, "A", as.Target.Name)
	assert.Equal(t, tokenizer.Assign, as.Op)

	st = parse(t, "a:+1")
	as, ok = st.(*AssignStmt)
	require.True(t, ok)
	assert.Equal(t, tokenizer.AssignPlus, as.Op)

	st = parse(t, "k:-2")
	as, ok = st.(*AssignStmt)
	require.True(t, ok)
	assert.Equal(t, tokenizer.AssignMinus, as.Op)

	st = parse(t, "name$=\"World\"")
	as, ok = st.(*AssignStmt)
	require.True(t, ok)
	assert.Equal(t, "NAME$", as.Target.Name)

	st = parse(t, "greet(\"World\")")
	_, ok = st.(*CallStmt)
	require.True(t, ok)

	st = parse(t, "PROC greet(name$)")
	ps, ok := st.(*ProcStmt)
	require.True(t, ok)
	assert.Equal(t, []Param{{Name: "NAME$"}}, ps.Params)
	assert.False(t, ps.IsFunc)

	st = parse(t, "FUNC square(n)")
	ps, ok = st.(*ProcStmt)
	require.True(t, ok)
	assert.True(t, ps.IsFunc)

	st = parse(t, "DIM a(3), s$ OF 5")
	_, ok = st.(*DimStmt)
	require.True(t, ok)

	st = parse(t, "s$(2:4):=\"ab\"")
	as, ok = st.(*AssignStmt)
	require.True(t, ok)
	require.NotNil(t, as.Target.Sub)

	st = parse(t, "INPUT \"Name: \": n$")
	_, ok = st.(*InputStmt)
	require.True(t, ok)

	st = parse(t, "GOTO dort")
	_, ok = st.(*GotoStmt)
	require.True(t, ok)
	st = parse(t, "dort:")
	_, ok = st.(*LabelStmt)
	require.True(t, ok)

	st = parse(t, "IF a THEN PRINT a")
	ifs, ok := st.(*IfStmt)
	require.True(t, ok)
	assert.NotNil(t, ifs.Body)

	st = parse(t, "IF a THEN")
	ifs, ok = st.(*IfStmt)
	require.True(t, ok)
	assert.Nil(t, ifs.Body)

	st = parse(t, "FOR i#:=1 TO 3 STEP 2 DO")
	fs, ok := st.(*ForStmt)
	require.True(t, ok)
	assert.True(t, fs.HasStep)
	assert.False(t, fs.DownTo)
	assert.Nil(t, fs.Body)

	st = parse(t, "FOR i#:=3 DOWNTO 1 DO PRINT i#")
	fs, ok = st.(*ForStmt)
	require.True(t, ok)
	assert.True(t, fs.DownTo)
	assert.NotNil(t, fs.Body)

	st = parse(t, `PRINT "a";1,`)
	pr, ok := st.(*PrintStmt)
	require.True(t, ok)
	assert.True(t, pr.Trail)
	assert.Len(t, pr.Exprs, 2)

	toks, err = tokenizer.Tokenize("10 // Kommentar")
	require.NoError(t, err)
	st, err = Parse(toks[1:])
	require.NoError(t, err)
	assert.Nil(t, st)
}

func TestParseRefClosedImport(t *testing.T) {
	st := parse(t, "PROC p(REF n#, a()) CLOSED")
	ps, ok := st.(*ProcStmt)
	require.True(t, ok)
	assert.True(t, ps.Closed)
	assert.Equal(t, []Param{{Name: "N#", Ref: true}, {Name: "A", Array: true}}, ps.Params)

	st = parse(t, "IMPORT x, a()")
	im, ok := st.(*ImportStmt)
	require.True(t, ok)
	assert.Equal(t, "X", im.Items[0].Name)
	assert.True(t, im.Items[1].Array)
}

func TestParseCase(t *testing.T) {
	st := parse(t, "CASE f OF")
	cs, ok := st.(*CaseStmt)
	require.True(t, ok)
	_, ok = cs.Expr.(*VarExpr)
	require.True(t, ok)

	st = parse(t, "WHEN <=2,5")
	w, ok := st.(*WhenStmt)
	require.True(t, ok)
	assert.Equal(t, tokenizer.Le, w.Op)
	assert.Len(t, w.Exprs, 2)

	st = parse(t, "WHEN 6,7")
	w, ok = st.(*WhenStmt)
	require.True(t, ok)
	assert.Equal(t, tokenizer.Eq, w.Op)
}

func TestParseBuiltin(t *testing.T) {
	st := parse(t, "PRINT ABS(-3), RND, RND(1,6)")
	pr, ok := st.(*PrintStmt)
	require.True(t, ok)
	require.Len(t, pr.Exprs, 3)
	abs, ok := pr.Exprs[0].(*BuiltinExpr)
	require.True(t, ok)
	assert.Equal(t, tokenizer.Abs, abs.Op)
	rnd, ok := pr.Exprs[1].(*BuiltinExpr)
	require.True(t, ok)
	assert.Empty(t, rnd.Args)
	two, ok := pr.Exprs[2].(*BuiltinExpr)
	require.True(t, ok)
	assert.Len(t, two.Args, 2)
}

func TestParseFiles(t *testing.T) {
	st := parse(t, `OPEN FILE 1,"a",APPEND`)
	op, ok := st.(*OpenStmt)
	require.True(t, ok)
	assert.Equal(t, OpenAppend, op.Mode)

	st = parse(t, `OPEN FILE 1,"a",RANDOM 40 READONLY`)
	op, ok = st.(*OpenStmt)
	require.True(t, ok)
	assert.Equal(t, OpenRandom, op.Mode)
	assert.True(t, op.ReadOnly)
	assert.NotNil(t, op.RecLen)

	assert.Equal(t, op, parse(t, `OPEN FILE 1,"a",RANDOM 40 read only`))
	for _, suffix := range []string{"READ", "READ OTHER", "READ ONLY WRITEONLY"} {
		tokens, err := tokenizer.Tokenize(`OPEN FILE 1,"a",RANDOM 40 ` + suffix)
		require.NoError(t, err)
		_, err = Parse(tokens)
		require.Error(t, err, suffix)
	}

	st = parse(t, `OPEN FILE 2,"a",RANDOM 8 WRITEONLY`)
	op, ok = st.(*OpenStmt)
	require.True(t, ok)
	assert.True(t, op.WriteOnly)

	st = parse(t, `PRINT FILE 1,2: "a"; b`)
	pr, ok := st.(*PrintStmt)
	require.True(t, ok)
	assert.NotNil(t, pr.File)
	assert.NotNil(t, pr.Rec)
	assert.Len(t, pr.Exprs, 2)

	st = parse(t, `INPUT FILE 1: a$, b#`)
	in, ok := st.(*InputStmt)
	require.True(t, ok)
	assert.NotNil(t, in.File)
	assert.Nil(t, in.Rec)
	assert.Len(t, in.Vars, 2)

	st = parse(t, `READ FILE 2,3: a`)
	rd, ok := st.(*ReadFileStmt)
	require.True(t, ok)
	assert.NotNil(t, rd.Rec)

	st = parse(t, `PRINT # 1: "a"`)
	pr, ok = st.(*PrintStmt)
	require.True(t, ok)
	assert.NotNil(t, pr.File)

	st = parse(t, `WRITE FILE 2: a, b$`)
	wr, ok := st.(*WriteStmt)
	require.True(t, ok)
	assert.Nil(t, wr.Rec)
}

func TestBuiltinArgumentsAfterPrintSeparator(t *testing.T) {
	for _, expr := range []string{"PI", "PI()", "ERRTEXT$", "DIR$()", "RND", "RND()", "RND(3)", "RND(1,3)", "LEN(\"a\")", "EOF(1)"} {
		stmt := parse(t, "PRINT 1;"+expr)
		items := stmt.(*PrintStmt).Exprs
		require.Len(t, items, 2, expr)
		require.IsType(t, &BuiltinExpr{}, items[1], expr)
	}
	for _, expr := range []string{"PI(1)", "RND(1,2,3)", "LEN", "ABS()", "EOF(1,2)"} {
		tokens, err := tokenizer.Tokenize("PRINT 1;" + expr)
		require.NoError(t, err)
		_, err = Parse(tokens)
		require.Error(t, err, expr)
	}
}

func TestParseErrors(t *testing.T) {
	for _, src := range []string{"PEEK(1)", "POKE 1,2", "SYS 1", `PRINT PEEK(1)`} {
		toks, err := tokenizer.Tokenize(src)
		require.NoError(t, err)
		_, err = Parse(toks)
		require.Error(t, err, src)
		assert.Contains(t, err.Error(), "Hardwareplattform", src)
	}

	toks, err := tokenizer.Tokenize("PRINT 1 2")
	require.NoError(t, err)
	_, err = Parse(toks)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unerwartet")

	st := parse(t, "TRAP ESC-")
	esc, ok := st.(*TrapEscStmt)
	require.True(t, ok)
	assert.False(t, esc.On)
	st = parse(t, "TRAP ESC+")
	esc, ok = st.(*TrapEscStmt)
	require.True(t, ok)
	assert.True(t, esc.On)
	st = parse(t, "TRAP")
	_, ok = st.(*TrapStmt)
	require.True(t, ok)

	toks, err = tokenizer.Tokenize("TRAP ESC")
	require.NoError(t, err)
	_, err = Parse(toks)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "+ oder -")

	toks, err = tokenizer.Tokenize("PRINT 1; ENDIF")
	require.NoError(t, err)
	_, err = Parse(toks)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "allein")
}

func TestParseSequence(t *testing.T) {
	st := parse(t, `PRINT "a";1`)
	pr, ok := st.(*PrintStmt)
	require.True(t, ok)
	assert.Len(t, pr.Exprs, 2)

	st = parse(t, "a:=1; b:=2; PRINT a")
	seq, ok := st.(*SeqStmt)
	require.True(t, ok)
	require.Len(t, seq.Stmts, 3)
	_, ok = seq.Stmts[0].(*AssignStmt)
	require.True(t, ok)
	_, ok = seq.Stmts[2].(*PrintStmt)
	require.True(t, ok)

	st = parse(t, "PRINT a; b:=1")
	seq, ok = st.(*SeqStmt)
	require.True(t, ok)
	require.Len(t, seq.Stmts, 2)
	pr, ok = seq.Stmts[0].(*PrintStmt)
	require.True(t, ok)
	assert.Len(t, pr.Exprs, 1)
	assert.False(t, pr.Trail)

	st = parse(t, "IF a THEN PRINT a; b:=1")
	seq, ok = st.(*SeqStmt)
	require.True(t, ok)
	ifs, ok := seq.Stmts[0].(*IfStmt)
	require.True(t, ok)
	_, ok = ifs.Body.(*PrintStmt)
	require.True(t, ok)
	_, ok = seq.Stmts[1].(*AssignStmt)
	require.True(t, ok)

	st = parse(t, "FOR i#:=1 TO 3 DO s:=s+1; PRINT s")
	seq, ok = st.(*SeqStmt)
	require.True(t, ok)
	fs, ok := seq.Stmts[0].(*ForStmt)
	require.True(t, ok)
	_, ok = fs.Body.(*AssignStmt)
	require.True(t, ok)
}
