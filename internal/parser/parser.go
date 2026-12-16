package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/willie68/gocomal/internal/tokenizer"
)

// Parse liest eine Anweisung oder mehrere, die durch ";" getrennt sind. Keine Token ergeben nil.
func Parse(tokens []tokenizer.Token) (Stmt, error) {
	p := &parser{tok: tokens}
	if p.peek().Kind == tokenizer.EOF {
		return nil, nil
	}
	st, err := p.sequence()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind != tokenizer.EOF {
		return nil, p.unexpected()
	}
	return st, nil
}

// sequence liest Anweisungen, die durch ";" getrennt sind. Eine einzelne Anweisung bleibt ohne Hülle.
func (p *parser) sequence() (Stmt, error) {
	var stmts []Stmt
	for {
		st, err := p.statement()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, st)
		if p.peek().Kind != tokenizer.Semi {
			break
		}
		p.advance()
		if p.peek().Kind == tokenizer.EOF {
			return nil, fmt.Errorf("Anweisung erwartet")
		}
	}
	if len(stmts) == 1 {
		return stmts[0], nil
	}
	for _, st := range stmts {
		if standsAlone(st) {
			return nil, fmt.Errorf("Strukturanweisung muss allein auf der Zeile stehen")
		}
	}
	return &SeqStmt{Stmts: stmts}, nil
}

// standsAlone gilt für Anweisungen, die einen Block öffnen oder schließen.
// Die Kurzform von IF, FOR und WHILE (Rumpf in derselben Anweisung) darf in einer Folge stehen.
func standsAlone(st Stmt) bool {
	switch s := st.(type) {
	case *IfStmt:
		return s.Body == nil
	case *ForStmt:
		return s.Body == nil
	case *WhileStmt:
		return s.Body == nil
	case *ElifStmt, *ElseStmt, *EndIfStmt,
		*CaseStmt, *WhenStmt, *OtherwiseStmt, *EndCaseStmt,
		*TrapStmt, *HandlerStmt, *EndTrapStmt,
		*EndForStmt, *EndWhileStmt,
		*RepeatStmt, *UntilStmt,
		*LoopStmt, *EndLoopStmt,
		*ProcStmt, *EndProcStmt:
		return true
	default:
		return false
	}
}

type parser struct {
	tok []tokenizer.Token
	pos int
}

func (p *parser) peek() tokenizer.Token {
	if p.pos >= len(p.tok) {
		return tokenizer.Token{Kind: tokenizer.EOF, Text: "Zeilenende"}
	}
	return p.tok[p.pos]
}

func (p *parser) advance() tokenizer.Token {
	t := p.peek()
	if p.pos < len(p.tok) {
		p.pos++
	}
	return t
}

func (p *parser) unexpected() error {
	t := p.peek()
	return fmt.Errorf("unerwartet: %s", t.Text)
}

func (p *parser) statement() (Stmt, error) {
	switch p.peek().Kind {
	case tokenizer.Print:
		return p.printStmt()
	case tokenizer.Zone:
		return p.zoneStmt()
	case tokenizer.If:
		return p.ifStmt()
	case tokenizer.Elif:
		return p.elifStmt()
	case tokenizer.Else:
		p.advance()
		return &ElseStmt{After: -1}, nil
	case tokenizer.EndIf:
		p.advance()
		return &EndIfStmt{}, nil
	case tokenizer.Case:
		return p.caseStmt()
	case tokenizer.When:
		return p.whenStmt()
	case tokenizer.Otherwise:
		p.advance()
		return &OtherwiseStmt{After: -1}, nil
	case tokenizer.EndCase:
		p.advance()
		return &EndCaseStmt{}, nil
	case tokenizer.Trap:
		return p.trapHead()
	case tokenizer.Trace:
		return p.traceStmt()
	case tokenizer.Page:
		return p.pageStmt()
	case tokenizer.Cursor:
		return p.cursorStmt()
	case tokenizer.Quit, tokenizer.Renumber, tokenizer.Edit:
		return nil, fmt.Errorf("%s nur im Direktmodus", p.peek().Text)
	case tokenizer.Handler:
		p.advance()
		return &HandlerStmt{After: -1}, nil
	case tokenizer.EndTrap:
		p.advance()
		return &EndTrapStmt{}, nil
	case tokenizer.Retry:
		p.advance()
		return &RetryStmt{}, nil
	case tokenizer.For:
		return p.forStmt()
	case tokenizer.EndFor, tokenizer.Next:
		return p.endFor()
	case tokenizer.While:
		return p.whileStmt()
	case tokenizer.EndWhile:
		p.advance()
		return &EndWhileStmt{Head: -1}, nil
	case tokenizer.Repeat:
		p.advance()
		return &RepeatStmt{}, nil
	case tokenizer.Until:
		return p.untilStmt()
	case tokenizer.Loop:
		p.advance()
		return &LoopStmt{After: -1}, nil
	case tokenizer.EndLoop:
		p.advance()
		return &EndLoopStmt{Head: -1}, nil
	case tokenizer.Exit:
		return p.exitStmt()
	case tokenizer.Null:
		p.advance()
		return &NullStmt{}, nil
	case tokenizer.Stop:
		return p.stopStmt()
	case tokenizer.Run:
		p.advance()
		if !p.more() {
			return nil, fmt.Errorf("RUN ohne Dateinamen nur im Direktmodus")
		}
		file, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &RunStmt{File: file}, nil
	case tokenizer.End:
		p.advance()
		return &EndStmt{}, nil
	case tokenizer.Proc:
		return p.procStmt(false)
	case tokenizer.Func:
		return p.procStmt(true)
	case tokenizer.EndProc:
		return p.endProcStmt(false)
	case tokenizer.EndFunc:
		return p.endProcStmt(true)
	case tokenizer.Return:
		return p.returnStmt()
	case tokenizer.Import, tokenizer.Global:
		return p.importStmt()
	case tokenizer.Local:
		return p.localStmt()
	case tokenizer.Select:
		return p.selectStmt()
	case tokenizer.Dir:
		return p.dirStmt()
	case tokenizer.Del, tokenizer.Delete:
		return p.deleteStmt()
	case tokenizer.Os, tokenizer.Pass:
		return p.osStmt()
	case tokenizer.Chdir, tokenizer.Mkdir, tokenizer.Rmdir:
		return p.pathStmt()
	case tokenizer.Unit:
		return p.unitStmt()
	case tokenizer.Exec:
		return p.execStmt()
	case tokenizer.Dim:
		return p.dimStmt()
	case tokenizer.Input:
		return p.inputStmt()
	case tokenizer.Data:
		return p.dataStmt()
	case tokenizer.Read:
		return p.readStmt()
	case tokenizer.Open:
		return p.openStmt()
	case tokenizer.Close:
		return p.closeStmt()
	case tokenizer.Write:
		return p.writeStmt()
	case tokenizer.Restore:
		return p.restoreStmt()
	case tokenizer.Goto:
		return p.gotoStmt()
	case tokenizer.Ident:
		return p.nameStmt()
	default:
		if name, ok := hardwareOnly(p.peek().Kind); ok {
			return nil, hardwareError(name)
		}
		if _, ok := keywordText(p.peek().Kind); ok {
			return nil, fmt.Errorf("%s wird noch nicht unterstützt", p.peek().Text)
		}
		return nil, p.unexpected()
	}
}

func hardwareOnly(k tokenizer.Kind) (string, bool) {
	switch k {
	case tokenizer.Peek, tokenizer.Poke, tokenizer.Sys:
		return k.String(), true
	default:
		return "", false
	}
}

func hardwareError(name string) error {
	return fmt.Errorf("%s wird auf dieser Hardwareplattform nicht unterstützt", name)
}

func keywordText(k tokenizer.Kind) (string, bool) {
	s := k.String()
	if s == "" || strings.HasPrefix(s, "token(") {
		return "", false
	}
	switch k {
	case tokenizer.Num, tokenizer.Str, tokenizer.Ident, tokenizer.EOF,
		tokenizer.Plus, tokenizer.Minus, tokenizer.Star, tokenizer.Slash, tokenizer.Power,
		tokenizer.Assign, tokenizer.AssignPlus, tokenizer.AssignMinus, tokenizer.Eq, tokenizer.Lt, tokenizer.Le, tokenizer.Gt, tokenizer.Ge, tokenizer.Ne,
		tokenizer.LParen, tokenizer.RParen, tokenizer.Comma, tokenizer.Semi, tokenizer.Colon:
		return "", false
	default:
		return s, true
	}
}

func (p *parser) nameStmt() (Stmt, error) {
	if p.peek().Kind == tokenizer.Ident && p.pos+1 < len(p.tok) && p.tok[p.pos+1].Kind == tokenizer.Colon {
		name := p.advance().Text
		p.advance()
		return &LabelStmt{Name: name}, nil
	}
	lv, err := p.lvalue()
	if err != nil {
		return nil, err
	}
	if op, ok := assignOp(p.peek().Kind); ok {
		p.advance()
		expr, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &AssignStmt{Target: lv, Expr: expr, Op: op}, nil
	}
	if lv.Sub != nil {
		return nil, fmt.Errorf("Zuweisung erwartet")
	}
	return &CallStmt{Name: lv.Name, Args: lv.Index}, nil
}

func (p *parser) lvalue() (LValue, error) {
	if p.peek().Kind != tokenizer.Ident {
		return LValue{}, fmt.Errorf("Name erwartet")
	}
	lv := LValue{Name: p.advance().Text}
	if p.peek().Kind != tokenizer.LParen {
		return lv, nil
	}
	if p.colonInParens() {
		sub, err := p.substr()
		if err != nil {
			return LValue{}, err
		}
		lv.Sub = sub
		return lv, nil
	}
	args, err := p.argList()
	if err != nil {
		return LValue{}, err
	}
	lv.Index = args
	if p.peek().Kind == tokenizer.LParen && p.colonInParens() {
		sub, err := p.substr()
		if err != nil {
			return LValue{}, err
		}
		lv.Sub = sub
	}
	return lv, nil
}

func (p *parser) colonInParens() bool {
	if p.peek().Kind != tokenizer.LParen {
		return false
	}
	depth := 0
	for i := p.pos; i < len(p.tok); i++ {
		switch p.tok[i].Kind {
		case tokenizer.LParen:
			depth++
		case tokenizer.RParen:
			depth--
			if depth == 0 {
				return false
			}
		case tokenizer.Colon:
			if depth == 1 {
				return true
			}
		}
	}
	return false
}

func (p *parser) argList() ([]Expr, error) {
	if p.peek().Kind != tokenizer.LParen {
		return nil, nil
	}
	p.advance()
	if p.peek().Kind == tokenizer.RParen {
		p.advance()
		return []Expr{}, nil
	}
	var args []Expr
	for {
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		args = append(args, e)
		if p.peek().Kind != tokenizer.Comma {
			break
		}
		p.advance()
	}
	if p.peek().Kind != tokenizer.RParen {
		return nil, fmt.Errorf(") erwartet")
	}
	p.advance()
	return args, nil
}

func (p *parser) substr() (*Substr, error) {
	if p.peek().Kind != tokenizer.LParen {
		return nil, fmt.Errorf("( erwartet")
	}
	p.advance()
	sub := &Substr{}
	if p.peek().Kind != tokenizer.Colon {
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		sub.Start = e
	}
	if p.peek().Kind != tokenizer.Colon {
		return nil, fmt.Errorf(": erwartet")
	}
	p.advance()
	if p.peek().Kind != tokenizer.RParen {
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		sub.End = e
	}
	if p.peek().Kind != tokenizer.RParen {
		return nil, fmt.Errorf(") erwartet")
	}
	p.advance()
	return sub, nil
}

func (p *parser) procStmt(isFunc bool) (Stmt, error) {
	p.advance()
	if p.peek().Kind != tokenizer.Ident {
		return nil, fmt.Errorf("Name erwartet")
	}
	st := &ProcStmt{Name: p.advance().Text, IsFunc: isFunc, After: -1, End: -1}
	if p.peek().Kind == tokenizer.LParen {
		st.Listed = true
		p.advance()
		if p.peek().Kind != tokenizer.RParen {
			seen := map[string]bool{}
			for {
				par, err := p.param()
				if err != nil {
					return nil, err
				}
				key := strings.ToUpper(par.Name)
				if seen[key] {
					return nil, fmt.Errorf("Parameter %s doppelt", key)
				}
				seen[key] = true
				st.Params = append(st.Params, par)
				if p.peek().Kind != tokenizer.Comma {
					break
				}
				p.advance()
			}
		}
		if p.peek().Kind != tokenizer.RParen {
			return nil, fmt.Errorf(") erwartet")
		}
		p.advance()
	}
	if p.peek().Kind == tokenizer.Closed {
		p.advance()
		st.Closed = true
	}
	if err := p.externalTail(st); err != nil {
		return nil, err
	}
	return st, nil
}

func (p *parser) param() (Param, error) {
	par := Param{}
	switch p.peek().Kind {
	case tokenizer.Ref:
		p.advance()
		par.Ref = true
	case tokenizer.Name:
		p.advance()
		par.NamePass = true
	case tokenizer.Proc:
		p.advance()
		par.Proc = true
	case tokenizer.Func:
		p.advance()
		par.Func = true
	}
	if p.peek().Kind != tokenizer.Ident {
		return Param{}, fmt.Errorf("Parameter erwartet")
	}
	par.Name = p.advance().Text
	if p.peek().Kind == tokenizer.LParen {
		if par.NamePass {
			return Param{}, fmt.Errorf("NAME ohne ()")
		}
		if par.Proc || par.Func {
			return Param{}, fmt.Errorf("Prozedur ohne ()")
		}
		p.advance()
		if p.peek().Kind != tokenizer.RParen {
			return Param{}, fmt.Errorf(") erwartet")
		}
		p.advance()
		par.Array = true
	}
	return par, nil
}

func (p *parser) externalTail(st *ProcStmt) error {
	switch p.peek().Kind {
	case tokenizer.Static:
		p.advance()
		st.Static = true
	case tokenizer.Dynamic:
		p.advance()
		st.Dynamic = true
	}
	if st.Static || st.Dynamic {
		if p.peek().Kind != tokenizer.External {
			word := "STATIC"
			if st.Dynamic {
				word = "DYNAMIC"
			}
			return fmt.Errorf("%s nur zusammen mit EXTERNAL", word)
		}
	}
	if p.peek().Kind != tokenizer.External {
		return nil
	}
	p.advance()
	e, err := p.expr()
	if err != nil {
		return err
	}
	st.File = e
	return nil
}

func (p *parser) importStmt() (Stmt, error) {
	p.advance()
	st := &ImportStmt{}
	if p.peek().Kind == tokenizer.Ident && p.pos+1 < len(p.tok) && p.tok[p.pos+1].Kind == tokenizer.Colon {
		st.From = p.advance().Text
		p.advance()
	}
	if p.peek().Kind == tokenizer.EOF {
		return nil, fmt.Errorf("Name erwartet")
	}
	for {
		if p.peek().Kind != tokenizer.Ident {
			return nil, fmt.Errorf("Name erwartet")
		}
		item := ImportItem{Name: p.advance().Text}
		if p.peek().Kind == tokenizer.LParen {
			p.advance()
			if p.peek().Kind != tokenizer.RParen {
				return nil, fmt.Errorf(") erwartet")
			}
			p.advance()
			item.Array = true
		}
		st.Items = append(st.Items, item)
		if p.peek().Kind != tokenizer.Comma {
			break
		}
		p.advance()
	}
	return st, nil
}

func (p *parser) selectStmt() (Stmt, error) {
	p.advance()
	st := &SelectStmt{}
	switch p.peek().Kind {
	case tokenizer.Input:
		st.Input = true
	case tokenizer.Output:
	default:
		return nil, fmt.Errorf("INPUT oder OUTPUT erwartet")
	}
	p.advance()
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	st.File = e
	return st, nil
}

func (p *parser) dirStmt() (Stmt, error) {
	p.advance()
	st := &DirStmt{}
	if !p.more() {
		return st, nil
	}
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	st.Pattern = e
	return st, nil
}

func (p *parser) deleteStmt() (Stmt, error) {
	p.advance()
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &DeleteStmt{Name: e}, nil
}

func (p *parser) osStmt() (Stmt, error) {
	p.advance()
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &OsStmt{Cmd: e}, nil
}

func (p *parser) pathStmt() (Stmt, error) {
	op := p.advance().Kind
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &PathStmt{Op: op, Path: e}, nil
}

func (p *parser) unitStmt() (Stmt, error) {
	p.advance()
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &UnitStmt{Name: e}, nil
}

func (p *parser) endProcStmt(isFunc bool) (Stmt, error) {
	p.advance()
	st := &EndProcStmt{IsFunc: isFunc}
	if p.peek().Kind == tokenizer.Ident {
		st.Name = p.advance().Text
	}
	return st, nil
}

func (p *parser) returnStmt() (Stmt, error) {
	p.advance()
	st := &ReturnStmt{}
	if p.more() {
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		st.Expr = e
	}
	return st, nil
}

func (p *parser) execStmt() (Stmt, error) {
	p.advance()
	if p.peek().Kind != tokenizer.Ident {
		return nil, fmt.Errorf("Name erwartet")
	}
	st := &CallStmt{Name: p.advance().Text}
	if p.peek().Kind == tokenizer.LParen {
		args, err := p.argList()
		if err != nil {
			return nil, err
		}
		st.Args = args
	}
	return st, nil
}

func (p *parser) dimStmt() (Stmt, error) {
	p.advance()
	items, err := p.dimList(false)
	if err != nil {
		return nil, err
	}
	return &DimStmt{Items: items}, nil
}

func (p *parser) localStmt() (Stmt, error) {
	p.advance()
	items, err := p.dimList(true)
	if err != nil {
		return nil, err
	}
	return &LocalStmt{Items: items}, nil
}

func (p *parser) dimList(bare bool) ([]DimItem, error) {
	var items []DimItem
	for {
		item, err := p.dimItem(bare)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		if p.peek().Kind != tokenizer.Comma {
			break
		}
		p.advance()
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("Name erwartet")
	}
	return items, nil
}

func (p *parser) dimItem(bare bool) (DimItem, error) {
	if p.peek().Kind != tokenizer.Ident {
		return DimItem{}, fmt.Errorf("Name erwartet")
	}
	item := DimItem{Name: p.advance().Text}
	if p.peek().Kind == tokenizer.LParen {
		p.advance()
		for {
			b := DimBound{}
			e, err := p.expr()
			if err != nil {
				return DimItem{}, err
			}
			if p.peek().Kind == tokenizer.Colon {
				p.advance()
				b.Low = e
				b.High, err = p.expr()
				if err != nil {
					return DimItem{}, err
				}
			} else {
				b.High = e
			}
			item.Bounds = append(item.Bounds, b)
			if p.peek().Kind != tokenizer.Comma {
				break
			}
			p.advance()
		}
		if p.peek().Kind != tokenizer.RParen {
			return DimItem{}, fmt.Errorf(") erwartet")
		}
		p.advance()
	}
	if p.peek().Kind == tokenizer.Of {
		p.advance()
		e, err := p.expr()
		if err != nil {
			return DimItem{}, err
		}
		item.StrLen = e
	}
	if !bare && len(item.Bounds) == 0 && item.StrLen == nil {
		return DimItem{}, fmt.Errorf("Dimension erwartet")
	}
	return item, nil
}

func (p *parser) inputStmt() (Stmt, error) {
	p.advance()
	st := &InputStmt{}
	if p.peek().Kind == tokenizer.File {
		file, rec, err := p.fileAddr()
		if err != nil {
			return nil, err
		}
		vars, err := p.lvalueList()
		if err != nil {
			return nil, err
		}
		st.File = file
		st.Rec = rec
		st.Vars = vars
		return st, nil
	}
	if p.peek().Kind == tokenizer.Str && p.pos+1 < len(p.tok) && p.tok[p.pos+1].Kind == tokenizer.Colon {
		st.Prompt = &StringExpr{Value: p.advance().Text}
		p.advance()
	}
	for {
		lv, err := p.lvalue()
		if err != nil {
			return nil, err
		}
		st.Vars = append(st.Vars, lv)
		if p.peek().Kind != tokenizer.Comma {
			break
		}
		p.advance()
	}
	if len(st.Vars) == 0 {
		return nil, fmt.Errorf("Name erwartet")
	}
	return st, nil
}

func (p *parser) dataStmt() (Stmt, error) {
	p.advance()
	exprs, err := p.exprList()
	if err != nil {
		return nil, err
	}
	if len(exprs) == 0 {
		return nil, fmt.Errorf("Ausdruck erwartet")
	}
	return &DataStmt{Exprs: exprs}, nil
}

func (p *parser) readStmt() (Stmt, error) {
	p.advance()
	if p.peek().Kind == tokenizer.File {
		num, rec, err := p.fileAddr()
		if err != nil {
			return nil, err
		}
		vars, err := p.lvalueList()
		if err != nil {
			return nil, err
		}
		return &ReadFileStmt{File: num, Rec: rec, Vars: vars}, nil
	}
	vars, err := p.lvalueList()
	if err != nil {
		return nil, err
	}
	return &ReadStmt{Vars: vars}, nil
}

func (p *parser) openStmt() (Stmt, error) {
	p.advance()
	if p.peek().Kind != tokenizer.File {
		return nil, fmt.Errorf("FILE erwartet")
	}
	p.advance()
	num, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind != tokenizer.Comma {
		return nil, fmt.Errorf(", erwartet")
	}
	p.advance()
	name, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind != tokenizer.Comma {
		return nil, fmt.Errorf(", erwartet")
	}
	p.advance()
	st := &OpenStmt{File: num, Name: name}
	switch p.peek().Kind {
	case tokenizer.Read:
		st.Mode = OpenRead
		p.advance()
	case tokenizer.Write:
		st.Mode = OpenWrite
		p.advance()
	case tokenizer.Append:
		st.Mode = OpenAppend
		p.advance()
	case tokenizer.Random:
		st.Mode = OpenRandom
		p.advance()
		length, err := p.expr()
		if err != nil {
			return nil, err
		}
		st.RecLen = length
		switch p.peek().Kind {
		case tokenizer.ReadOnly:
			p.advance()
			st.ReadOnly = true
		case tokenizer.Read:
			p.advance()
			// ONLY ist außerhalb dieses Zusatzes ein gültiger Variablenname.
			if p.peek().Kind != tokenizer.Ident || p.peek().Text != "ONLY" {
				return nil, fmt.Errorf("ONLY erwartet")
			}
			p.advance()
			st.ReadOnly = true
		}
		if p.peek().Kind == tokenizer.WriteOnly {
			if st.ReadOnly {
				return nil, fmt.Errorf("READONLY oder WRITEONLY")
			}
			st.WriteOnly = true
			p.advance()
		}
	default:
		return nil, fmt.Errorf("READ, WRITE, APPEND oder RANDOM erwartet")
	}
	return st, nil
}

func (p *parser) closeStmt() (Stmt, error) {
	p.advance()
	if p.peek().Kind != tokenizer.File {
		return &CloseStmt{}, nil
	}
	p.advance()
	files, err := p.exprList()
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("Dateinummer erwartet")
	}
	return &CloseStmt{Files: files}, nil
}

func (p *parser) writeStmt() (Stmt, error) {
	p.advance()
	num, rec, err := p.fileAddr()
	if err != nil {
		return nil, err
	}
	vars, err := p.lvalueList()
	if err != nil {
		return nil, err
	}
	return &WriteStmt{File: num, Rec: rec, Vars: vars}, nil
}

// fileAddr liest FILE nummer[, satz]:. Das Schlüsselwort FILE steht noch an.
func (p *parser) fileAddr() (Expr, Expr, error) {
	if p.peek().Kind != tokenizer.File {
		return nil, nil, fmt.Errorf("FILE erwartet")
	}
	p.advance()
	num, err := p.expr()
	if err != nil {
		return nil, nil, err
	}
	var rec Expr
	if p.peek().Kind == tokenizer.Comma {
		p.advance()
		rec, err = p.expr()
		if err != nil {
			return nil, nil, err
		}
	}
	if p.peek().Kind != tokenizer.Colon {
		return nil, nil, fmt.Errorf(": erwartet")
	}
	p.advance()
	return num, rec, nil
}

func (p *parser) restoreStmt() (Stmt, error) {
	p.advance()
	st := &RestoreStmt{}
	if p.peek().Kind == tokenizer.Ident {
		st.Label = p.advance().Text
	}
	return st, nil
}

func (p *parser) gotoStmt() (Stmt, error) {
	p.advance()
	if p.peek().Kind != tokenizer.Ident {
		return nil, fmt.Errorf("Marke erwartet")
	}
	return &GotoStmt{Name: p.advance().Text, Target: -1}, nil
}

func (p *parser) exprList() ([]Expr, error) {
	if p.peek().Kind == tokenizer.EOF {
		return nil, nil
	}
	var exprs []Expr
	for {
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, e)
		if p.peek().Kind != tokenizer.Comma {
			break
		}
		p.advance()
	}
	return exprs, nil
}

func (p *parser) lvalueList() ([]LValue, error) {
	var vars []LValue
	for {
		lv, err := p.lvalue()
		if err != nil {
			return nil, err
		}
		vars = append(vars, lv)
		if p.peek().Kind != tokenizer.Comma {
			break
		}
		p.advance()
	}
	if len(vars) == 0 {
		return nil, fmt.Errorf("Name erwartet")
	}
	return vars, nil
}

func (p *parser) zoneStmt() (Stmt, error) {
	p.advance()
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &ZoneStmt{Width: e}, nil
}

func (p *parser) printStmt() (Stmt, error) {
	p.advance()
	st := &PrintStmt{}
	if p.peek().Kind == tokenizer.File {
		file, rec, err := p.fileAddr()
		if err != nil {
			return nil, err
		}
		st.File = file
		st.Rec = rec
	}
	if p.peek().Kind == tokenizer.Colon && p.pos+1 < len(p.tok) && p.tok[p.pos+1].Kind == tokenizer.Using {
		p.advance()
	}
	if p.peek().Kind == tokenizer.Using {
		p.advance()
		format, err := p.expr()
		if err != nil {
			return nil, err
		}
		if p.peek().Kind != tokenizer.Colon {
			return nil, fmt.Errorf(": erwartet")
		}
		p.advance()
		st.Using = format
	}
	if p.peek().Kind == tokenizer.EOF {
		if st.Using != nil {
			return nil, fmt.Errorf("Ausdruck erwartet")
		}
		return st, nil
	}
	if p.peek().Kind == tokenizer.Semi && p.semiStartsStatement() {
		return st, nil
	}
	if p.peek().Kind == tokenizer.Semi || p.peek().Kind == tokenizer.Comma {
		return nil, p.unexpected()
	}
	for {
		e, tab, err := p.printItem()
		if err != nil {
			return nil, err
		}
		st.Exprs = append(st.Exprs, e)
		st.Tabs = append(st.Tabs, tab)
		sep := tokenizer.Kind(0)
		if p.peek().Kind == tokenizer.Comma || (p.peek().Kind == tokenizer.Semi && !p.semiStartsStatement()) {
			sep = p.advance().Kind
		}
		st.Seps = append(st.Seps, sep)
		if sep != 0 && p.peek().Kind == tokenizer.EOF {
			st.Trail = true
			break
		}
		if sep == 0 {
			break
		}
	}
	return st, nil
}

// semiStartsStatement erkennt, ob ";" eine weitere Anweisung einleitet
// und nicht zum PRINT-Abstand gehört.
func (p *parser) semiStartsStatement() bool {
	i := p.pos + 1
	if i >= len(p.tok) {
		return false
	}
	if p.tok[i].Kind == tokenizer.Ident {
		return identStartsStatement(p.tok, i)
	}
	return !canStartPrintItem(p.tok[i].Kind)
}

func identStartsStatement(toks []tokenizer.Token, i int) bool {
	i++
	if i < len(toks) && toks[i].Kind == tokenizer.LParen {
		i = skipParens(toks, i)
		if i < len(toks) && toks[i].Kind == tokenizer.LParen {
			i = skipParens(toks, i)
		}
		return i < len(toks) && isAssignOp(toks[i].Kind)
	}
	if i >= len(toks) {
		return false
	}
	return isAssignOp(toks[i].Kind) || toks[i].Kind == tokenizer.Colon
}

func isAssignOp(k tokenizer.Kind) bool {
	_, ok := assignOp(k)
	return ok
}

func assignOp(k tokenizer.Kind) (tokenizer.Kind, bool) {
	switch k {
	case tokenizer.Assign, tokenizer.Eq:
		return tokenizer.Assign, true
	case tokenizer.AssignPlus, tokenizer.AssignMinus:
		return k, true
	default:
		return 0, false
	}
}

func skipParens(toks []tokenizer.Token, i int) int {
	depth := 0
	for ; i < len(toks); i++ {
		switch toks[i].Kind {
		case tokenizer.LParen:
			depth++
		case tokenizer.RParen:
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return i
}

func canStartPrintItem(k tokenizer.Kind) bool {
	switch k {
	case tokenizer.Num, tokenizer.Str, tokenizer.Ident, tokenizer.LParen,
		tokenizer.Plus, tokenizer.Minus, tokenizer.Not, tokenizer.True, tokenizer.False,
		tokenizer.Eod, tokenizer.Tab:
		return true
	default:
		return builtinArity(k) >= 0
	}
}

func (p *parser) printItem() (Expr, bool, error) {
	if p.peek().Kind != tokenizer.Tab {
		e, err := p.expr()
		return e, false, err
	}
	p.advance()
	if p.peek().Kind != tokenizer.LParen {
		return nil, false, fmt.Errorf("( erwartet")
	}
	p.advance()
	e, err := p.expr()
	if err != nil {
		return nil, false, err
	}
	if p.peek().Kind != tokenizer.RParen {
		return nil, false, fmt.Errorf(") erwartet")
	}
	p.advance()
	return e, true, nil
}

// Eine Kurzform darf keinen mehrzeiligen Block öffnen oder schließen.
func (p *parser) inlineBody() (Stmt, error) {
	body, err := p.statement()
	if err != nil {
		return nil, err
	}
	if standsAlone(body) {
		return nil, fmt.Errorf("Strukturanweisung muss allein auf der Zeile stehen")
	}
	return body, nil
}

func (p *parser) ifStmt() (Stmt, error) {
	p.advance()
	cond, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind == tokenizer.Then {
		p.advance()
	}
	st := &IfStmt{Cond: cond, Next: -1, After: -1}
	if p.peek().Kind != tokenizer.EOF {
		body, err := p.inlineBody()
		if err != nil {
			return nil, err
		}
		st.Body = body
	}
	return st, nil
}

func (p *parser) caseStmt() (Stmt, error) {
	p.advance()
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind == tokenizer.Of {
		p.advance()
	}
	if p.peek().Kind != tokenizer.EOF {
		return nil, p.unexpected()
	}
	return &CaseStmt{Expr: e, Next: -1, After: -1}, nil
}

func (p *parser) whenStmt() (Stmt, error) {
	p.advance()
	op := tokenizer.Eq
	if isRelop(p.peek().Kind) {
		op = p.advance().Kind
	}
	if p.peek().Kind == tokenizer.EOF {
		return nil, fmt.Errorf("Ausdruck erwartet")
	}
	var exprs []Expr
	for {
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, e)
		if p.peek().Kind != tokenizer.Comma {
			break
		}
		p.advance()
	}
	return &WhenStmt{Op: op, Exprs: exprs, Next: -1, After: -1}, nil
}

func isRelop(k tokenizer.Kind) bool {
	switch k {
	case tokenizer.Eq, tokenizer.Ne, tokenizer.Lt, tokenizer.Le, tokenizer.Gt, tokenizer.Ge:
		return true
	default:
		return false
	}
}

func (p *parser) elifStmt() (Stmt, error) {
	p.advance()
	cond, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind == tokenizer.Then {
		p.advance()
	}
	return &ElifStmt{Cond: cond, Next: -1, After: -1}, nil
}

func (p *parser) forTarget() (LValue, error) {
	target, err := p.lvalue()
	if err != nil {
		return LValue{}, err
	}
	if target.Sub != nil || strings.HasSuffix(target.Name, "$") || (target.Index != nil && len(target.Index) == 0) {
		return LValue{}, fmt.Errorf("numerische Zählvariable erwartet")
	}
	return target, nil
}

func (p *parser) forStmt() (Stmt, error) {
	p.advance()
	target, err := p.forTarget()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind != tokenizer.Assign && p.peek().Kind != tokenizer.Eq {
		return nil, fmt.Errorf("Zuweisung erwartet")
	}
	p.advance()
	from, err := p.expr()
	if err != nil {
		return nil, err
	}
	st := &ForStmt{Target: target, From: from, After: -1}
	switch p.peek().Kind {
	case tokenizer.To:
		p.advance()
	case tokenizer.Downto:
		p.advance()
		st.DownTo = true
	default:
		return nil, fmt.Errorf("TO erwartet")
	}
	to, err := p.expr()
	if err != nil {
		return nil, err
	}
	st.To = to
	if p.peek().Kind == tokenizer.Step {
		p.advance()
		step, err := p.expr()
		if err != nil {
			return nil, err
		}
		st.Step = step
		st.HasStep = true
	}
	if p.peek().Kind == tokenizer.Do {
		p.advance()
	}
	if p.peek().Kind != tokenizer.EOF {
		body, err := p.inlineBody()
		if err != nil {
			return nil, err
		}
		st.Body = body
	}
	return st, nil
}

func (p *parser) endFor() (Stmt, error) {
	p.advance()
	st := &EndForStmt{}
	if p.peek().Kind == tokenizer.Ident {
		target, err := p.forTarget()
		if err != nil {
			return nil, err
		}
		st.Target = target
	}
	return st, nil
}

func (p *parser) whileStmt() (Stmt, error) {
	p.advance()
	cond, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind == tokenizer.Do {
		p.advance()
	}
	st := &WhileStmt{Cond: cond, After: -1}
	if p.peek().Kind != tokenizer.EOF {
		body, err := p.inlineBody()
		if err != nil {
			return nil, err
		}
		st.Body = body
	}
	return st, nil
}

func (p *parser) traceStmt() (Stmt, error) {
	p.advance()
	t := p.peek()
	if t.Kind != tokenizer.Ident || (t.Text != "ON" && t.Text != "OFF") {
		return nil, fmt.Errorf("ON oder OFF erwartet")
	}
	p.advance()
	if p.more() {
		return nil, p.unexpected()
	}
	return &TraceStmt{On: t.Text == "ON"}, nil
}

func (p *parser) pageStmt() (Stmt, error) {
	p.advance()
	if p.more() {
		return nil, p.unexpected()
	}
	return &PageStmt{}, nil
}

func (p *parser) cursorStmt() (Stmt, error) {
	p.advance()
	col, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind != tokenizer.Comma {
		return nil, fmt.Errorf(", erwartet")
	}
	p.advance()
	row, err := p.expr()
	if err != nil {
		return nil, err
	}
	if p.more() {
		return nil, p.unexpected()
	}
	return &CursorStmt{Col: col, Row: row}, nil
}

func (p *parser) trapHead() (Stmt, error) {
	p.advance()
	if p.peek().Kind != tokenizer.Esc {
		return &TrapStmt{Handler: -1, After: -1}, nil
	}
	p.advance()
	switch p.peek().Kind {
	case tokenizer.Plus:
		p.advance()
		return &TrapEscStmt{On: true}, nil
	case tokenizer.Minus:
		p.advance()
		return &TrapEscStmt{On: false}, nil
	default:
		return nil, fmt.Errorf("+ oder - erwartet")
	}
}

func (p *parser) exitStmt() (Stmt, error) {
	p.advance()
	st := &ExitStmt{Loop: -1}
	if p.peek().Kind == tokenizer.When || p.peek().Kind == tokenizer.If {
		p.advance()
		cond, err := p.expr()
		if err != nil {
			return nil, err
		}
		st.When = cond
	}
	return st, nil
}

func (p *parser) untilStmt() (Stmt, error) {
	p.advance()
	cond, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &UntilStmt{Cond: cond, Head: -1, After: -1}, nil
}

func (p *parser) stopStmt() (Stmt, error) {
	p.advance()
	st := &StopStmt{}
	if p.more() {
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		st.Expr = e
	}
	return st, nil
}

// more ist wahr, wenn in dieser Anweisung noch ein Ausdruck folgen kann.
// ";" trennt die nächste Anweisung und gehört nicht mehr dazu.
func (p *parser) more() bool {
	k := p.peek().Kind
	return k != tokenizer.EOF && k != tokenizer.Semi
}

func (p *parser) expr() (Expr, error) {
	return p.binary(1)
}

func (p *parser) binary(min int) (Expr, error) {
	left, err := p.unary()
	if err != nil {
		return nil, err
	}
	for {
		pr := prec(p.peek().Kind)
		if pr < min {
			break
		}
		op := p.advance().Kind
		if (op == tokenizer.And || op == tokenizer.Or) && p.peek().Kind == tokenizer.Then {
			p.advance()
			if op == tokenizer.And {
				op = tokenizer.AndThen
			} else {
				op = tokenizer.OrThen
			}
		}
		nextMin := pr + 1
		if op == tokenizer.Power {
			nextMin = pr
		}
		right, err := p.binary(nextMin)
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Op: op, Left: left, Right: right}
	}
	return left, nil
}

func (p *parser) unary() (Expr, error) {
	switch p.peek().Kind {
	case tokenizer.Not:
		p.advance()
		// NOT bindet schwächer als Vergleiche und stärker als AND.
		e, err := p.binary(prec(tokenizer.Eq))
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Op: tokenizer.Not, Expr: e}, nil
	case tokenizer.Plus, tokenizer.Minus:
		op := p.advance().Kind
		// Potenzen binden vor dem Vorzeichen, auch bei negativen Exponenten.
		e, err := p.binary(prec(tokenizer.Power))
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Op: op, Expr: e}, nil
	default:
		return p.primary()
	}
}

// builtinArity liefert die maximale Argumentzahl, bei anderen Token -1.
// RND erlaubt als einzige Funktion auch weniger als das Maximum.
func builtinArity(op tokenizer.Kind) int {
	switch op {
	case tokenizer.ErrText, tokenizer.ErrLine, tokenizer.Pi, tokenizer.Err, tokenizer.DirStr, tokenizer.UnitStr:
		return 0
	case tokenizer.Abs, tokenizer.Acs, tokenizer.Asn, tokenizer.Atn, tokenizer.Chr, tokenizer.Cos, tokenizer.Deg, tokenizer.Exp,
		tokenizer.Frac, tokenizer.IntKw, tokenizer.Len, tokenizer.Ln, tokenizer.Log, tokenizer.Ord, tokenizer.Rad,
		tokenizer.Round, tokenizer.Sgn, tokenizer.Sin, tokenizer.Spc, tokenizer.Sqr, tokenizer.StrFunc, tokenizer.Tan,
		tokenizer.Val, tokenizer.EofKw:
		return 1
	case tokenizer.Rnd:
		return 2
	default:
		return -1
	}
}

func (p *parser) builtin(op tokenizer.Kind, arity int) (Expr, error) {
	p.advance()
	if arity == 1 && p.peek().Kind != tokenizer.LParen {
		return nil, fmt.Errorf("( erwartet")
	}
	args, err := p.argList()
	if err != nil {
		return nil, err
	}
	switch {
	case arity == 0 && len(args) != 0:
		return nil, fmt.Errorf("%s: kein Argument erwartet", op.String())
	case arity == 1 && len(args) != 1:
		return nil, fmt.Errorf("%s: ein Argument erwartet", op.String())
	case len(args) > arity:
		return nil, fmt.Errorf("%s: zu viele Argumente", op.String())
	}
	return &BuiltinExpr{Op: op, Args: args}, nil
}

func (p *parser) primary() (Expr, error) {
	base, err := p.atom()
	if err != nil {
		return nil, err
	}
	// Ein Ausschnitt kann auch hinter einem Feldzugriff oder Ausdruck stehen.
	for p.peek().Kind == tokenizer.LParen && p.colonInParens() {
		sub, err := p.substr()
		if err != nil {
			return nil, err
		}
		base = &SubstrExpr{Base: base, Start: sub.Start, End: sub.End}
	}
	return base, nil
}

func (p *parser) atom() (Expr, error) {
	t := p.peek()
	switch t.Kind {
	case tokenizer.Num:
		p.advance()
		return numberLit(t.Text)
	case tokenizer.Str:
		p.advance()
		return &StringExpr{Value: t.Text}, nil
	case tokenizer.True:
		p.advance()
		return &NumberExpr{Int: 1}, nil
	case tokenizer.False:
		p.advance()
		return &NumberExpr{Int: 0}, nil
	case tokenizer.Eod:
		p.advance()
		return &EodExpr{}, nil
	case tokenizer.Ident:
		name := p.advance().Text
		if p.peek().Kind != tokenizer.LParen || p.colonInParens() {
			return &VarExpr{Name: name}, nil
		}
		args, err := p.argList()
		if err != nil {
			return nil, err
		}
		return &ApplyExpr{Name: name, Args: args}, nil
	case tokenizer.LParen:
		p.advance()
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		if p.peek().Kind != tokenizer.RParen {
			return nil, fmt.Errorf(") erwartet")
		}
		p.advance()
		return e, nil
	default:
		if arity := builtinArity(t.Kind); arity >= 0 {
			return p.builtin(t.Kind, arity)
		}
		if name, ok := hardwareOnly(t.Kind); ok {
			return nil, hardwareError(name)
		}
		if _, ok := keywordText(t.Kind); ok {
			return nil, fmt.Errorf("%s wird noch nicht unterstützt", t.Text)
		}
		return nil, p.unexpected()
	}
}

func numberLit(text string) (Expr, error) {
	floatText := strings.ContainsAny(text, ".eE")
	if floatText {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("ungültige Zahl")
		}
		return &NumberExpr{Float: f, IsFloat: true}, nil
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		f, ferr := strconv.ParseFloat(text, 64)
		if ferr != nil {
			return nil, fmt.Errorf("ungültige Zahl")
		}
		return &NumberExpr{Float: f, IsFloat: true}, nil
	}
	return &NumberExpr{Int: n}, nil
}

func prec(k tokenizer.Kind) int {
	switch k {
	case tokenizer.Or, tokenizer.OrThen, tokenizer.Eor:
		return 1
	case tokenizer.And, tokenizer.AndThen:
		return 2
	case tokenizer.Eq, tokenizer.Ne, tokenizer.Lt, tokenizer.Gt, tokenizer.Le, tokenizer.Ge, tokenizer.In:
		return 3
	case tokenizer.Plus, tokenizer.Minus:
		return 4
	case tokenizer.Star, tokenizer.Slash, tokenizer.Div, tokenizer.Mod:
		return 5
	case tokenizer.Power:
		return 6
	default:
		return -1
	}
}
