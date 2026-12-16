// Package runtime führt COMAL-Anweisungen aus.
package runtime

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/willie68/gocomal/internal/parser"
	"github.com/willie68/gocomal/internal/program"
	"github.com/willie68/gocomal/internal/tokenizer"
)

const (
	valInt = iota
	valFloat
	valStr
)

const maxStr = 40

// Value ist ein COMAL-Wert.
type Value struct {
	Kind  int
	Int   int64
	Float float64
	Str   string
}

type bound struct {
	low, high int
}

type arrayVal struct {
	dims  []bound
	elems []Value
}

// slot hält einen skalaren Wert oder ein Feld. maxStr ist die maximale Länge einer Zeichenkette, 0 heißt 40.
// nameExpr wertet einen NAME-Parameter bei jedem Lesen in nameEnv aus.
type slot struct {
	val      Value
	maxStr   int
	arr      *arrayVal
	nameExpr parser.Expr
	nameEnv  *Env
	nameFor  string
}

// Env ist der Variablenraum. Namen liegen in Großschreibung.
// parent folgt der Aufrufkette, lexical der Verschachtelung im Quelltext.
// name ist der Prozedurname oder "_PROGRAM". routines bindet PROC- und FUNC-Parameter.
type Env struct {
	name     string
	vars     map[string]*slot
	local    map[string]bool
	param    map[string]bool
	routines map[string]routine
	parent   *Env
	lexical  *Env
	proc     *procInfo
	closed   bool
	zone     int
	cont     *continuation
	files    map[int]*comalFile
	selIn    *os.File
	selOut   *os.File
	unit     string
	trace    bool
}

func NewEnv() *Env {
	return &Env{name: "_PROGRAM", vars: map[string]*slot{}, closed: true}
}

func (e *Env) Clear() {
	e.vars = map[string]*slot{}
	e.local = nil
	e.param = nil
	e.routines = nil
	e.parent = nil
	e.lexical = nil
	e.proc = nil
	e.closed = true
	if e.name == "" {
		e.name = "_PROGRAM"
	}
	e.cont = nil
	e.CloseFiles()
}

func (e *Env) SetZone(n int) {
	e.root().zone = n
}

func (e *Env) Zone() int {
	return e.root().zone
}

func (e *Env) root() *Env {
	for e.parent != nil {
		e = e.parent
	}
	return e
}

func (e *Env) Get(name string) (Value, error) {
	s, err := e.scalar(name)
	if err != nil {
		return Value{}, err
	}
	return s.val, nil
}

func (e *Env) scalar(name string) (*slot, error) {
	name = strings.ToUpper(name)
	s, ok := e.find(name)
	if !ok {
		return nil, fmt.Errorf("Variable %s ist nicht definiert", name)
	}
	if s.arr != nil {
		return nil, fmt.Errorf("%s: Index fehlt", name)
	}
	return s, nil
}

// home ist die nächste geschlossene Umgebung. Das Hauptprogramm ist geschlossen.
func (e *Env) home() *Env {
	for e != nil && !e.closed {
		e = e.lexical
	}
	return e
}

func (e *Env) find(name string) (*slot, bool) {
	if e.local[name] {
		s, ok := e.vars[name]
		return s, ok
	}
	if e.closed {
		s, ok := e.vars[name]
		return s, ok
	}
	h := e.home()
	if h == nil {
		return nil, false
	}
	s, ok := h.vars[name]
	return s, ok
}

func (e *Env) Set(name string, v Value) error {
	name = strings.ToUpper(name)
	if e.local[name] {
		return e.writeSlot(e.vars[name], name, v)
	}
	dest := e
	if !dest.closed {
		dest = dest.home()
	}
	if s, ok := dest.vars[name]; ok {
		return e.writeSlot(s, name, v)
	}
	val, err := coerceLimit(name, v, maxStr)
	if err != nil {
		return err
	}
	dest.vars[name] = &slot{val: val, maxStr: maxStr}
	return nil
}

func (e *Env) writeSlot(s *slot, name string, v Value) error {
	if s.arr != nil {
		return fmt.Errorf("%s: Index fehlt", name)
	}
	limit := s.maxStr
	if limit <= 0 {
		limit = maxStr
	}
	val, err := coerceLimit(name, v, limit)
	if err != nil {
		return err
	}
	s.val = val
	return nil
}

func coerce(name string, v Value) (Value, error) {
	return coerceLimit(name, v, maxStr)
}

func coerceLimit(name string, v Value, limit int) (Value, error) {
	if limit <= 0 {
		limit = maxStr
	}
	switch {
	case strings.HasSuffix(name, "$"):
		if v.Kind != valStr {
			return Value{}, fmt.Errorf("%s: Zeichenkette erwartet", name)
		}
		r := []rune(v.Str)
		if len(r) > limit {
			v.Str = string(r[:limit])
		}
		return v, nil
	case strings.HasSuffix(name, "#"):
		if v.Kind != valInt {
			return Value{}, fmt.Errorf("%s: Ganzzahl erwartet", name)
		}
		if v.Int < -32768 || v.Int > 32767 {
			return Value{}, fmt.Errorf("%s: außerhalb -32768 bis 32767", name)
		}
		return v, nil
	default:
		switch v.Kind {
		case valInt:
			return Value{Kind: valFloat, Float: float64(v.Int)}, nil
		case valFloat:
			return v, nil
		default:
			return Value{}, fmt.Errorf("%s: Zahl erwartet", name)
		}
	}
}

var (
	errStop   = errors.New("STOP")
	errEnd    = errors.New("END")
	errReturn = errors.New("RETURN")
	errEscape = errors.New("ESCAPE")
)

// Execute führt eine Direktanweisung aus.
func Execute(stmt parser.Stmt, env *Env, out io.Writer) error {
	return ExecuteInput(stmt, env, out, nil)
}

// ExecuteInput führt eine Direktanweisung aus. in liefert Zeilen für INPUT.
func ExecuteInput(stmt parser.Stmt, env *Env, out io.Writer, in io.Reader) error {
	if stmt == nil {
		return nil
	}
	if env == nil {
		env = NewEnv()
	}
	if out == nil {
		out = io.Discard
	}
	m := &machine{env: env, main: &programImage{}, escOn: true}
	m.useIO(out, in)
	disarm := armEscape()
	defer disarm()
	clearEscape()
	err := m.execInline(stmt)
	var gs *gotoSignal
	if errors.As(err, &gs) {
		return fmt.Errorf("GOTO nur im Programm")
	}
	if errors.Is(err, errStop) || errors.Is(err, errEnd) || errors.Is(err, errEscape) {
		return nil
	}
	return err
}

// Run prüft die Struktur und führt das Programm aus. Die Umgebung wird zu Beginn geleert.
func Run(p *program.Program, env *Env, out io.Writer) error {
	return RunInput(p, env, out, nil)
}

// Scan prüft die Programmstruktur, ohne es auszuführen.
func Scan(p *program.Program) error {
	lines := p.Lines()
	if len(lines) == 0 {
		return fmt.Errorf("Kein Programm im Speicher")
	}
	_, err := compile(lines)
	return err
}

// RunInput ist Run mit einer Eingabequelle für INPUT.
func RunInput(p *program.Program, env *Env, out io.Writer, in io.Reader) error {
	if env == nil {
		env = NewEnv()
	}
	if out == nil {
		out = io.Discard
	}
	env.Clear()
	lines := p.Lines()
	if len(lines) == 0 {
		return fmt.Errorf("Kein Programm im Speicher")
	}
	img, err := compile(lines)
	if err != nil {
		return err
	}
	m := &machine{main: img, modules: make(map[*procInfo]*procInfo), env: env, escOn: true}
	m.useIO(out, in)
	defer env.root().closeSelect()
	return m.run(0)
}

func compile(lines []program.Line) (*programImage, error) {
	stmts := make([]parser.Stmt, len(lines))
	for i, ln := range lines {
		toks, err := tokenizer.Tokenize(ln.Source)
		if err != nil {
			return nil, fmt.Errorf("Syntaxfehler in %d: %s", ln.Number, err.Error())
		}
		if len(toks) > 0 {
			if _, ok, _ := tokenizer.IsLineNumber(toks[0]); ok {
				toks = toks[1:]
			}
		}
		st, err := parser.Parse(toks)
		if err != nil {
			return nil, fmt.Errorf("Syntaxfehler in %d: %s", ln.Number, err.Error())
		}
		stmts[i] = st
	}
	img := &programImage{lines: lines, stmts: stmts}
	if err := link(img); err != nil {
		return nil, err
	}
	return img, nil
}

type caseFrame struct {
	val       Value
	searching bool
	head      int
	after     int
}

type forFrame struct {
	name  string
	to    Value
	step  Value
	head  int
	after int
}

type lineError struct {
	Line int
	Err  error
}

func (e *lineError) Error() string {
	return fmt.Sprintf("Laufzeitfehler in %d: %s", e.Line, e.Err.Error())
}

type gotoSignal struct {
	target int
}

func (g *gotoSignal) Error() string { return "GOTO" }

type machine struct {
	main          *programImage
	modules       map[*procInfo]*procInfo
	env           *Env
	out           io.Writer
	in            io.Reader
	screen        io.Writer
	keyboard      io.Reader
	col           int
	reader        *bufio.Reader
	jump          bool
	cases         []caseFrame
	fors          []forFrame
	dataPos       int
	ret           Value
	hasRet        bool
	calls         []callFrame
	traps         []trapFrame
	retPC         int
	pauseAt       int
	paused        bool
	escOn         bool
	errText       string
	errLine       int
	errCode       int
	definingLocal bool
}

func (m *machine) image() *programImage {
	if m.env.proc != nil {
		return m.env.proc.image
	}
	return m.main
}

func (m *machine) afterInline(pc int, err error) (int, error) {
	var gs *gotoSignal
	if errors.As(err, &gs) {
		return gs.target, nil
	}
	var rs *retrySignal
	if errors.As(err, &rs) {
		return rs.target, nil
	}
	return pc + 1, err
}

func (m *machine) execLine(pc int) (int, error) {
	m.leaveBlocks(pc)
	m.retPC = pc + 1
	img := m.image()
	if m.env.root().trace {
		fmt.Fprintln(m.out, img.lines[pc].Source)
	}
	switch s := img.stmts[pc].(type) {
	case nil:
		return pc + 1, nil
	case *parser.PrintStmt, *parser.ZoneStmt, *parser.ImportStmt, *parser.AssignStmt, *parser.StopStmt, *parser.EndStmt,
		*parser.CallStmt, *parser.ReturnStmt, *parser.DimStmt, *parser.LocalStmt, *parser.InputStmt,
		*parser.ReadStmt, *parser.RestoreStmt, *parser.DataStmt, *parser.LabelStmt, *parser.GotoStmt,
		*parser.OpenStmt, *parser.CloseStmt, *parser.ReadFileStmt, *parser.WriteStmt,
		*parser.SeqStmt, *parser.TrapEscStmt, *parser.SelectStmt, *parser.DirStmt,
		*parser.DeleteStmt, *parser.OsStmt, *parser.PathStmt, *parser.UnitStmt,
		*parser.TraceStmt, *parser.PageStmt, *parser.CursorStmt:
		return m.afterInline(pc, m.execInline(img.stmts[pc]))
	case *parser.ProcStmt:
		if s.After < 0 {
			return 0, fmt.Errorf("unvollständige Anweisung")
		}
		return s.After, nil
	case *parser.EndProcStmt:
		if m.env.proc == nil {
			name := "ENDPROC"
			if s.IsFunc {
				name = "ENDFUNC"
			}
			return 0, fmt.Errorf("%s außerhalb", name)
		}
		return 0, errReturn
	case *parser.IfStmt:
		if s.Body != nil {
			return m.afterInline(pc, m.execInline(s))
		}
		return m.execIf(pc, s)
	case *parser.ElifStmt:
		return m.execElif(pc, s)
	case *parser.ElseStmt:
		if m.jump {
			m.jump = false
			return pc + 1, nil
		}
		if s.After < 0 {
			return 0, fmt.Errorf("unvollständige Anweisung")
		}
		return s.After, nil
	case *parser.EndIfStmt:
		m.jump = false
		return pc + 1, nil
	case *parser.CaseStmt:
		return m.execCase(pc, s)
	case *parser.WhenStmt:
		return m.execWhen(pc, s)
	case *parser.OtherwiseStmt:
		return m.execOtherwise(pc, s)
	case *parser.EndCaseStmt:
		return m.execEndCase(pc)
	case *parser.TrapStmt:
		return m.execTrap(pc, s)
	case *parser.HandlerStmt:
		return m.execHandler(s)
	case *parser.EndTrapStmt:
		return m.execEndTrap()
	case *parser.RetryStmt:
		return m.execRetry()
	case *parser.ForStmt:
		if s.Body != nil {
			return m.afterInline(pc, m.execInline(s))
		}
		return m.execFor(pc, s)
	case *parser.EndForStmt:
		return m.execEndFor(s)
	case *parser.WhileStmt:
		if s.Body != nil {
			return m.afterInline(pc, m.execInline(s))
		}
		if s.After < 0 {
			return 0, fmt.Errorf("unvollständige Anweisung")
		}
		ok, err := m.truthyExpr(s.Cond)
		if err != nil {
			return 0, err
		}
		if !ok {
			return s.After, nil
		}
		return pc + 1, nil
	case *parser.EndWhileStmt:
		if s.Head < 0 {
			return 0, fmt.Errorf("unvollständige Anweisung")
		}
		return s.Head, nil
	case *parser.RepeatStmt:
		return pc + 1, nil
	case *parser.UntilStmt:
		if s.Head < 0 {
			return 0, fmt.Errorf("unvollständige Anweisung")
		}
		ok, err := m.truthyExpr(s.Cond)
		if err != nil {
			return 0, err
		}
		if ok {
			return s.After, nil
		}
		return s.Head + 1, nil
	case *parser.LoopStmt:
		if s.After < 0 {
			return 0, fmt.Errorf("unvollständige Anweisung")
		}
		if m.escapeHit() {
			return 0, errEscape
		}
		return pc + 1, nil
	case *parser.EndLoopStmt:
		if s.Head < 0 {
			return 0, fmt.Errorf("unvollständige Anweisung")
		}
		return s.Head, nil
	case *parser.ExitStmt:
		leave, err := m.leaveLoop(s)
		if err != nil || !leave {
			if err != nil {
				return 0, err
			}
			return pc + 1, nil
		}
		return m.loopAfter(s)
	case *parser.NullStmt:
		return pc + 1, nil
	default:
		return 0, fmt.Errorf("unvollständige Anweisung")
	}
}

func (m *machine) execInline(stmt parser.Stmt) error {
	switch s := stmt.(type) {
	case *parser.PrintStmt:
		return m.doPrint(s)
	case *parser.ZoneStmt:
		return m.doZone(s)
	case *parser.ImportStmt:
		return m.doImport(s)
	case *parser.AssignStmt:
		return m.doAssign(s)
	case *parser.CallStmt:
		_, err := m.invoke(s.Name, s.Args, false)
		return err
	case *parser.ReturnStmt:
		return m.doReturn(s)
	case *parser.DimStmt:
		return m.doDim(s)
	case *parser.LocalStmt:
		return m.doLocal(s)
	case *parser.SelectStmt:
		return m.doSelect(s)
	case *parser.DirStmt:
		return m.doDir(s)
	case *parser.DeleteStmt:
		return m.doDelete(s)
	case *parser.OsStmt:
		return m.doOs(s)
	case *parser.PathStmt:
		return m.doPath(s)
	case *parser.UnitStmt:
		return m.doUnit(s)
	case *parser.InputStmt:
		return m.doInput(s)
	case *parser.ReadStmt:
		return m.doRead(s)
	case *parser.OpenStmt:
		return m.doOpen(s)
	case *parser.CloseStmt:
		return m.doClose(s)
	case *parser.ReadFileStmt:
		return m.doReadFile(s)
	case *parser.WriteStmt:
		return m.doWriteFile(s)
	case *parser.RestoreStmt:
		m.dataPos = s.Pos
		return nil
	case *parser.DataStmt, *parser.LabelStmt:
		return nil
	case *parser.GotoStmt:
		if s.Target < 0 {
			return fmt.Errorf("Marke %s fehlt", s.Name)
		}
		return &gotoSignal{target: s.Target}
	case *parser.IfStmt:
		if s.Body == nil {
			return fmt.Errorf("unvollständige Anweisung")
		}
		ok, err := m.truthyExpr(s.Cond)
		if err != nil || !ok {
			return err
		}
		return m.execInline(s.Body)
	case *parser.ForStmt:
		if s.Body == nil {
			return fmt.Errorf("unvollständige Anweisung")
		}
		return m.forInline(s)
	case *parser.WhileStmt:
		if s.Body == nil {
			return fmt.Errorf("unvollständige Anweisung")
		}
		for {
			if m.escapeHit() {
				return errEscape
			}
			ok, err := m.truthyExpr(s.Cond)
			if err != nil || !ok {
				return err
			}
			if err := m.execInline(s.Body); err != nil {
				return err
			}
		}
	case *parser.RetryStmt:
		next, err := m.execRetry()
		if err != nil {
			return err
		}
		return &retrySignal{target: next}
	case *parser.StopStmt:
		return m.doStop(s)
	case *parser.EndStmt:
		return errEnd
	case *parser.TrapEscStmt:
		m.escOn = s.On
		return nil
	case *parser.TraceStmt:
		return m.doTrace(s)
	case *parser.PageStmt:
		return m.doPage()
	case *parser.CursorStmt:
		return m.doCursor(s)
	case *parser.ExitStmt:
		leave, err := m.leaveLoop(s)
		if err != nil || !leave {
			return err
		}
		target, err := m.loopAfter(s)
		if err != nil {
			return err
		}
		return &gotoSignal{target: target}
	case *parser.NullStmt:
		return nil
	case *parser.SeqStmt:
		for _, sub := range s.Stmts {
			if err := m.execInline(sub); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unvollständige Anweisung")
	}
}

func (m *machine) execCase(pc int, s *parser.CaseStmt) (int, error) {
	if s.Next < 0 {
		return 0, fmt.Errorf("unvollständige Anweisung")
	}
	v, err := m.eval(s.Expr)
	if err != nil {
		return 0, err
	}
	m.cases = append(m.cases, caseFrame{val: v, searching: true, head: pc, after: s.After})
	return s.Next, nil
}

func (m *machine) execWhen(pc int, s *parser.WhenStmt) (int, error) {
	if s.Next < 0 || s.After < 0 {
		return 0, fmt.Errorf("unvollständige Anweisung")
	}
	top, err := m.topCase()
	if err != nil {
		return 0, err
	}
	if !top.searching {
		return m.leaveCase(s.After)
	}
	ok, err := m.matchWhen(top.val, s)
	if err != nil {
		return 0, err
	}
	if ok {
		top.searching = false
		return pc + 1, nil
	}
	return s.Next, nil
}

func (m *machine) execOtherwise(pc int, s *parser.OtherwiseStmt) (int, error) {
	if s.After < 0 {
		return 0, fmt.Errorf("unvollständige Anweisung")
	}
	top, err := m.topCase()
	if err != nil {
		return 0, err
	}
	if !top.searching {
		return m.leaveCase(s.After)
	}
	top.searching = false
	return pc + 1, nil
}

func (m *machine) execEndCase(pc int) (int, error) {
	if len(m.cases) == 0 {
		return 0, fmt.Errorf("ENDCASE außerhalb")
	}
	m.cases = m.cases[:len(m.cases)-1]
	return pc + 1, nil
}

func (m *machine) topCase() (*caseFrame, error) {
	if len(m.cases) == 0 {
		return nil, fmt.Errorf("außerhalb von CASE")
	}
	return &m.cases[len(m.cases)-1], nil
}

func (m *machine) leaveCase(after int) (int, error) {
	if len(m.cases) == 0 {
		return 0, fmt.Errorf("CASE unvollständig")
	}
	m.cases = m.cases[:len(m.cases)-1]
	return after, nil
}

func (m *machine) matchWhen(val Value, s *parser.WhenStmt) (bool, error) {
	for _, e := range s.Exprs {
		right, err := m.eval(e)
		if err != nil {
			return false, err
		}
		c, err := compare(val, right)
		if err != nil {
			return false, err
		}
		ok := false
		switch s.Op {
		case tokenizer.Eq:
			ok = c == 0
		case tokenizer.Ne:
			ok = c != 0
		case tokenizer.Lt:
			ok = c < 0
		case tokenizer.Gt:
			ok = c > 0
		case tokenizer.Le:
			ok = c <= 0
		case tokenizer.Ge:
			ok = c >= 0
		default:
			return false, fmt.Errorf("Vergleich erwartet")
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

func (m *machine) execIf(pc int, s *parser.IfStmt) (int, error) {
	if s.Next < 0 {
		return 0, fmt.Errorf("unvollständige Anweisung")
	}
	ok, err := m.truthyExpr(s.Cond)
	if err != nil {
		return 0, err
	}
	if ok {
		m.jump = false
		return pc + 1, nil
	}
	m.jump = true
	return s.Next, nil
}

func (m *machine) execElif(pc int, s *parser.ElifStmt) (int, error) {
	if s.Next < 0 || s.After < 0 {
		return 0, fmt.Errorf("unvollständige Anweisung")
	}
	if !m.jump {
		return s.After, nil
	}
	ok, err := m.truthyExpr(s.Cond)
	if err != nil {
		return 0, err
	}
	if ok {
		m.jump = false
		return pc + 1, nil
	}
	m.jump = true
	return s.Next, nil
}

func (m *machine) execFor(pc int, s *parser.ForStmt) (int, error) {
	if s.After < 0 {
		return 0, fmt.Errorf("unvollständige Anweisung")
	}
	_, to, step, err := m.startFor(s)
	if err != nil {
		return 0, err
	}
	cur, err := m.env.Get(s.Var)
	if err != nil {
		return 0, err
	}
	done, err := past(cur, to, step)
	if err != nil {
		return 0, err
	}
	if done {
		return s.After, nil
	}
	m.fors = append(m.fors, forFrame{name: s.Var, to: to, step: step, head: pc, after: s.After})
	return pc + 1, nil
}

func (m *machine) execEndFor(s *parser.EndForStmt) (int, error) {
	if len(m.fors) == 0 {
		return 0, fmt.Errorf("ENDFOR ohne FOR")
	}
	top := m.fors[len(m.fors)-1]
	if s.Var != "" && s.Var != top.name {
		return 0, fmt.Errorf("ENDFOR %s passt nicht zu %s", s.Var, top.name)
	}
	cur, err := m.env.Get(top.name)
	if err != nil {
		return 0, err
	}
	next, err := addValues(cur, top.step)
	if err != nil {
		return 0, err
	}
	if err := m.env.Set(top.name, next); err != nil {
		return 0, err
	}
	cur, err = m.env.Get(top.name)
	if err != nil {
		return 0, err
	}
	done, err := past(cur, top.to, top.step)
	if err != nil {
		return 0, err
	}
	if done {
		m.fors = m.fors[:len(m.fors)-1]
		return top.after, nil
	}
	return top.head + 1, nil
}

func (m *machine) forInline(s *parser.ForStmt) error {
	_, to, step, err := m.startFor(s)
	if err != nil {
		return err
	}
	for {
		if m.escapeHit() {
			return errEscape
		}
		cur, err := m.env.Get(s.Var)
		if err != nil {
			return err
		}
		done, err := past(cur, to, step)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		if err := m.execInline(s.Body); err != nil {
			return err
		}
		cur, err = m.env.Get(s.Var)
		if err != nil {
			return err
		}
		next, err := addValues(cur, step)
		if err != nil {
			return err
		}
		if err := m.env.Set(s.Var, next); err != nil {
			return err
		}
	}
}

func (m *machine) startFor(s *parser.ForStmt) (from, to, step Value, err error) {
	from, err = m.eval(s.From)
	if err != nil {
		return
	}
	to, err = m.eval(s.To)
	if err != nil {
		return
	}
	if s.HasStep {
		step, err = m.eval(s.Step)
		if err != nil {
			return
		}
		// DOWNTO dreht die angegebene Schrittweite um. STEP -1 läuft damit nach oben
		// und die Schleife bricht vor dem Rumpf ab, wie in OpenComal beschrieben.
		if s.DownTo {
			step, err = negate(step)
			if err != nil {
				return
			}
		}
	} else if s.DownTo {
		step = Value{Kind: valInt, Int: -1}
	} else {
		step = Value{Kind: valInt, Int: 1}
	}
	from, err = coerce(s.Var, from)
	if err != nil {
		return
	}
	to, err = coerce(s.Var, to)
	if err != nil {
		return
	}
	step, err = coerce(s.Var, step)
	if err != nil {
		return
	}
	if isZero(step) {
		err = fmt.Errorf("Schrittweite 0")
		return
	}
	err = m.env.Set(s.Var, from)
	return
}

func (m *machine) doStop(s *parser.StopStmt) error {
	if s.Expr == nil {
		fmt.Fprintln(m.out, "STOP")
		return errStop
	}
	v, err := m.eval(s.Expr)
	if err != nil {
		return err
	}
	fmt.Fprintln(m.out, "STOP", format(v))
	return errStop
}

func (m *machine) leaveLoop(s *parser.ExitStmt) (bool, error) {
	if s.When == nil {
		return true, nil
	}
	return m.truthyExpr(s.When)
}

func (m *machine) loopAfter(s *parser.ExitStmt) (int, error) {
	stmts := m.image().stmts
	if s.Loop < 0 || s.Loop >= len(stmts) {
		return 0, fmt.Errorf("EXIT nur in LOOP")
	}
	loop, ok := stmts[s.Loop].(*parser.LoopStmt)
	if !ok || loop.After < 0 {
		return 0, fmt.Errorf("unvollständige Anweisung")
	}
	return loop.After, nil
}

func (m *machine) truthyExpr(e parser.Expr) (bool, error) {
	v, err := m.eval(e)
	if err != nil {
		return false, err
	}
	return truthy(v)
}

func (m *machine) eval(e parser.Expr) (Value, error) {
	switch x := e.(type) {
	case *parser.NumberExpr:
		if x.IsFloat {
			return Value{Kind: valFloat, Float: x.Float}, nil
		}
		return Value{Kind: valInt, Int: x.Int}, nil
	case *parser.StringExpr:
		return Value{Kind: valStr, Str: x.Value}, nil
	case *parser.VarExpr:
		if proc, ok := m.resolveCall(x.Name); ok {
			if !proc.IsFunc {
				return Value{}, fmt.Errorf("%s ist eine Prozedur", x.Name)
			}
			if len(proc.Params) != 0 {
				return Value{}, fmt.Errorf("%s: Parameter fehlen", x.Name)
			}
			return m.invoke(x.Name, nil, true)
		}
		return m.readScalar(x.Name)
	case *parser.ApplyExpr:
		if _, ok := m.resolveCall(x.Name); ok {
			return m.invoke(x.Name, x.Args, true)
		}
		ix, err := m.intArgs(x.Args)
		if err != nil {
			return Value{}, err
		}
		return m.env.getIndex(x.Name, ix)
	case *parser.SubstrExpr:
		return m.substr(x.Name, nil, x.Start, x.End)
	case *parser.BuiltinExpr:
		return m.evalBuiltin(x)
	case *parser.EodExpr:
		if m.dataPos >= len(m.main.data) {
			return Value{Kind: valInt, Int: 1}, nil
		}
		return Value{Kind: valInt, Int: 0}, nil
	case *parser.UnaryExpr:
		v, err := m.eval(x.Expr)
		if err != nil {
			return Value{}, err
		}
		return applyUnary(x.Op, v)
	case *parser.BinaryExpr:
		if x.Op == tokenizer.AndThen || x.Op == tokenizer.OrThen {
			return m.evalShort(x)
		}
		l, err := m.eval(x.Left)
		if err != nil {
			return Value{}, err
		}
		r, err := m.eval(x.Right)
		if err != nil {
			return Value{}, err
		}
		return applyBinary(x.Op, l, r)
	default:
		return Value{}, fmt.Errorf("unbekannter Ausdruck")
	}
}

func (m *machine) evalShort(x *parser.BinaryExpr) (Value, error) {
	l, err := m.eval(x.Left)
	if err != nil {
		return Value{}, err
	}
	lb, err := truthy(l)
	if err != nil {
		return Value{}, err
	}
	if x.Op == tokenizer.AndThen && !lb {
		return Value{Kind: valInt, Int: 0}, nil
	}
	if x.Op == tokenizer.OrThen && lb {
		return Value{Kind: valInt, Int: 1}, nil
	}
	r, err := m.eval(x.Right)
	if err != nil {
		return Value{}, err
	}
	rb, err := truthy(r)
	if err != nil {
		return Value{}, err
	}
	ok := lb && rb
	if x.Op == tokenizer.OrThen {
		ok = lb || rb
	}
	if ok {
		return Value{Kind: valInt, Int: 1}, nil
	}
	return Value{Kind: valInt, Int: 0}, nil
}

func applyUnary(op tokenizer.Kind, v Value) (Value, error) {
	switch op {
	case tokenizer.Plus:
		if v.Kind == valStr {
			return Value{}, fmt.Errorf("Zahl erwartet")
		}
		return v, nil
	case tokenizer.Minus:
		switch v.Kind {
		case valInt:
			return Value{Kind: valInt, Int: -v.Int}, nil
		case valFloat:
			return Value{Kind: valFloat, Float: -v.Float}, nil
		default:
			return Value{}, fmt.Errorf("Zahl erwartet")
		}
	case tokenizer.Not:
		ok, err := truthy(v)
		if err != nil {
			return Value{}, err
		}
		if ok {
			return Value{Kind: valInt, Int: 0}, nil
		}
		return Value{Kind: valInt, Int: 1}, nil
	default:
		return Value{}, fmt.Errorf("unbekannter Operator")
	}
}

func applyBinary(op tokenizer.Kind, l, r Value) (Value, error) {
	switch op {
	case tokenizer.Plus:
		if l.Kind == valStr || r.Kind == valStr {
			if l.Kind != valStr || r.Kind != valStr {
				return Value{}, fmt.Errorf("Zeichenketten erwartet")
			}
			return Value{Kind: valStr, Str: l.Str + r.Str}, nil
		}
		if l.Kind == valInt && r.Kind == valInt {
			return Value{Kind: valInt, Int: l.Int + r.Int}, nil
		}
		lf, lok := asFloat(l)
		rf, rok := asFloat(r)
		if !lok || !rok {
			return Value{}, fmt.Errorf("Zahlen erwartet")
		}
		return Value{Kind: valFloat, Float: lf + rf}, nil
	case tokenizer.Minus, tokenizer.Star:
		if l.Kind == valInt && r.Kind == valInt {
			if op == tokenizer.Minus {
				return Value{Kind: valInt, Int: l.Int - r.Int}, nil
			}
			return Value{Kind: valInt, Int: l.Int * r.Int}, nil
		}
		lf, lok := asFloat(l)
		rf, rok := asFloat(r)
		if !lok || !rok {
			return Value{}, fmt.Errorf("Zahlen erwartet")
		}
		if op == tokenizer.Minus {
			return Value{Kind: valFloat, Float: lf - rf}, nil
		}
		return Value{Kind: valFloat, Float: lf * rf}, nil
	case tokenizer.Slash:
		lf, lok := asFloat(l)
		rf, rok := asFloat(r)
		if !lok || !rok {
			return Value{}, fmt.Errorf("Zahlen erwartet")
		}
		if rf == 0 {
			return Value{}, fmt.Errorf("Division durch 0")
		}
		return Value{Kind: valFloat, Float: lf / rf}, nil
	case tokenizer.Power:
		lf, lok := asFloat(l)
		rf, rok := asFloat(r)
		if !lok || !rok {
			return Value{}, fmt.Errorf("Zahlen erwartet")
		}
		z := math.Pow(lf, rf)
		if math.IsNaN(z) || math.IsInf(z, 0) {
			return Value{}, fmt.Errorf("ungültige Zahl")
		}
		return Value{Kind: valFloat, Float: z}, nil
	case tokenizer.Div, tokenizer.Mod:
		li, lok := asInt(l)
		ri, rok := asInt(r)
		if !lok || !rok {
			return Value{}, fmt.Errorf("Zahlen erwartet")
		}
		if op == tokenizer.Mod && ri <= 0 {
			return Value{}, fmt.Errorf("MOD erwartet einen positiven Divisor")
		}
		if ri == 0 {
			return Value{}, fmt.Errorf("Division durch 0")
		}
		q := li / ri
		if op == tokenizer.Div {
			return Value{Kind: valInt, Int: q}, nil
		}
		return Value{Kind: valInt, Int: li - q*ri}, nil
	case tokenizer.Eq, tokenizer.Ne, tokenizer.Lt, tokenizer.Gt, tokenizer.Le, tokenizer.Ge:
		c, err := compare(l, r)
		if err != nil {
			return Value{}, err
		}
		ok := false
		switch op {
		case tokenizer.Eq:
			ok = c == 0
		case tokenizer.Ne:
			ok = c != 0
		case tokenizer.Lt:
			ok = c < 0
		case tokenizer.Gt:
			ok = c > 0
		case tokenizer.Le:
			ok = c <= 0
		case tokenizer.Ge:
			ok = c >= 0
		}
		if ok {
			return Value{Kind: valInt, Int: 1}, nil
		}
		return Value{Kind: valInt, Int: 0}, nil
	case tokenizer.In:
		if l.Kind != valStr || r.Kind != valStr {
			return Value{}, fmt.Errorf("Zeichenketten erwartet")
		}
		if l.Str == "" {
			return Value{Kind: valInt, Int: 0}, nil
		}
		i := strings.Index(r.Str, l.Str)
		if i < 0 {
			return Value{Kind: valInt, Int: 0}, nil
		}
		return Value{Kind: valInt, Int: int64(utf8.RuneCountInString(r.Str[:i]) + 1)}, nil
	case tokenizer.And, tokenizer.Or, tokenizer.Eor:
		lb, err := truthy(l)
		if err != nil {
			return Value{}, err
		}
		rb, err := truthy(r)
		if err != nil {
			return Value{}, err
		}
		var ok bool
		switch op {
		case tokenizer.And:
			ok = lb && rb
		case tokenizer.Or:
			ok = lb || rb
		default:
			ok = lb != rb
		}
		if ok {
			return Value{Kind: valInt, Int: 1}, nil
		}
		return Value{Kind: valInt, Int: 0}, nil
	default:
		return Value{}, fmt.Errorf("unbekannter Operator")
	}
}

func compare(l, r Value) (int, error) {
	if l.Kind == valStr || r.Kind == valStr {
		if l.Kind != valStr || r.Kind != valStr {
			return 0, fmt.Errorf("unvergleichbare Typen")
		}
		switch {
		case l.Str < r.Str:
			return -1, nil
		case l.Str > r.Str:
			return 1, nil
		default:
			return 0, nil
		}
	}
	if l.Kind == valInt && r.Kind == valInt {
		switch {
		case l.Int < r.Int:
			return -1, nil
		case l.Int > r.Int:
			return 1, nil
		default:
			return 0, nil
		}
	}
	lf, lok := asFloat(l)
	rf, rok := asFloat(r)
	if !lok || !rok {
		return 0, fmt.Errorf("Zahlen erwartet")
	}
	switch {
	case lf < rf:
		return -1, nil
	case lf > rf:
		return 1, nil
	default:
		return 0, nil
	}
}

func addValues(a, b Value) (Value, error) {
	return applyBinary(tokenizer.Plus, a, b)
}

func negate(v Value) (Value, error) {
	return applyUnary(tokenizer.Minus, v)
}

func truthy(v Value) (bool, error) {
	switch v.Kind {
	case valInt:
		return v.Int != 0, nil
	case valFloat:
		return v.Float != 0, nil
	default:
		return false, fmt.Errorf("Zahl erwartet")
	}
}

func asFloat(v Value) (float64, bool) {
	switch v.Kind {
	case valInt:
		return float64(v.Int), true
	case valFloat:
		return v.Float, true
	default:
		return 0, false
	}
}

func asInt(v Value) (int64, bool) {
	switch v.Kind {
	case valInt:
		return v.Int, true
	case valFloat:
		return int64(v.Float), true
	default:
		return 0, false
	}
}

func past(cur, to, step Value) (bool, error) {
	if cur.Kind == valFloat || to.Kind == valFloat || step.Kind == valFloat {
		c, cok := asFloat(cur)
		t, tok := asFloat(to)
		s, sok := asFloat(step)
		if !cok || !tok || !sok {
			return false, fmt.Errorf("Zahl erwartet")
		}
		if s >= 0 {
			return c > t, nil
		}
		return c < t, nil
	}
	if step.Int >= 0 {
		return cur.Int > to.Int, nil
	}
	return cur.Int < to.Int, nil
}

func isZero(v Value) bool {
	switch v.Kind {
	case valInt:
		return v.Int == 0
	case valFloat:
		return v.Float == 0
	default:
		return false
	}
}

func format(v Value) string {
	switch v.Kind {
	case valInt:
		return strconv.FormatInt(v.Int, 10)
	case valFloat:
		return strconv.FormatFloat(v.Float, 'g', 10, 64)
	case valStr:
		return v.Str
	default:
		return ""
	}
}
