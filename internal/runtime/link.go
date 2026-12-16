package runtime

import (
	"fmt"

	"github.com/willie68/gocomal/internal/parser"
	"github.com/willie68/gocomal/internal/program"
)

type frame struct {
	kind     string
	name     string
	index    int
	branches []int
	elseAt   int
}

type procInfo struct {
	*parser.ProcStmt
	Start int
	owner *procInfo // lexikalisch umschließende Routine, nil auf oberster Ebene
	image *programImage
}

type programImage struct {
	lines    []program.Line
	stmts    []parser.Stmt
	procs    map[string]*procInfo
	data     []parser.Expr
	dataLine []int
}

// link setzt Sprungziele für mehrzeilige IF, FOR, WHILE und REPEAT.
// Kurze Formen (Rumpf in derselben Zeile) bleiben außen vor.
func link(img *programImage) error {
	lines, stmts := img.lines, img.stmts
	img.procs = map[string]*procInfo{}
	var stack []frame
	labels := map[string]struct {
		index int
		owner string
	}{}
	var gotos []*parser.GotoStmt
	var gotoOwner []string
	var restores []*parser.RestoreStmt
	var restoreLine []int
	fail := func(i int, msg string) error {
		return fmt.Errorf("Zeile %d: %s", lines[i].Number, msg)
	}
	for i, st := range stmts {
		owner := procOwner(stack)
		for _, st := range expandLine(st) {
			if err := linkContext(st, stack, img.procs[owner]); err != nil {
				return fail(i, err.Error())
			}
			switch s := st.(type) {
			case *parser.IfStmt:
				if s.Body == nil {
					stack = append(stack, frame{kind: "IF", index: i, branches: []int{i}, elseAt: -1})
				}
			case *parser.ElifStmt:
				fr, err := matchFrame(stack, i, "IF", "ELIF", lines)
				if err != nil {
					return err
				}
				if fr.elseAt >= 0 {
					return fail(i, "ELIF nach ELSE")
				}
				if err := setNext(stmts, fr.branches[len(fr.branches)-1], i); err != nil {
					return err
				}
				fr.branches = append(fr.branches, i)
			case *parser.ElseStmt:
				fr, err := matchFrame(stack, i, "IF", "ELSE", lines)
				if err != nil {
					return err
				}
				if fr.elseAt >= 0 {
					return fail(i, "ELSE ohne IF")
				}
				if err := setNext(stmts, fr.branches[len(fr.branches)-1], i); err != nil {
					return err
				}
				fr.elseAt = i
			case *parser.EndIfStmt:
				fr, err := popFrame(&stack, i, "IF", "ENDIF", lines)
				if err != nil {
					return err
				}
				if fr.elseAt < 0 {
					last := fr.branches[len(fr.branches)-1]
					if err := setNext(stmts, last, i); err != nil {
						return err
					}
				}
				after := i + 1
				for _, b := range fr.branches {
					if err := setAfter(stmts, b, after); err != nil {
						return err
					}
				}
				if fr.elseAt >= 0 {
					stmts[fr.elseAt].(*parser.ElseStmt).After = after
				}
			case *parser.CaseStmt:
				stack = append(stack, frame{kind: "CASE", index: i, elseAt: -1})
			case *parser.WhenStmt:
				fr, err := matchFrame(stack, i, "CASE", "WHEN", lines)
				if err != nil {
					return err
				}
				if fr.elseAt >= 0 {
					return fail(i, "WHEN nach OTHERWISE")
				}
				if err := setCaseNext(stmts, fr, i); err != nil {
					return err
				}
				fr.branches = append(fr.branches, i)
			case *parser.OtherwiseStmt:
				fr, err := matchFrame(stack, i, "CASE", "OTHERWISE", lines)
				if err != nil {
					return err
				}
				if fr.elseAt >= 0 {
					return fail(i, "OTHERWISE ohne CASE")
				}
				if err := setCaseNext(stmts, fr, i); err != nil {
					return err
				}
				fr.elseAt = i
			case *parser.EndCaseStmt:
				fr, err := popFrame(&stack, i, "CASE", "ENDCASE", lines)
				if err != nil {
					return err
				}
				if fr.elseAt < 0 {
					if err := setCaseNext(stmts, &fr, i); err != nil {
						return err
					}
				}
				after := i + 1
				stmts[fr.index].(*parser.CaseStmt).After = after
				for _, b := range fr.branches {
					stmts[b].(*parser.WhenStmt).After = after
				}
				if fr.elseAt >= 0 {
					stmts[fr.elseAt].(*parser.OtherwiseStmt).After = after
				}
			case *parser.TrapStmt:
				stack = append(stack, frame{kind: "TRAP", index: i, elseAt: -1})
			case *parser.HandlerStmt:
				fr, err := matchFrame(stack, i, "TRAP", "HANDLER", lines)
				if err != nil {
					return err
				}
				if fr.elseAt >= 0 {
					return fail(i, "nur ein HANDLER")
				}
				fr.elseAt = i
			case *parser.EndTrapStmt:
				fr, err := popFrame(&stack, i, "TRAP", "ENDTRAP", lines)
				if err != nil {
					return err
				}
				ts := stmts[fr.index].(*parser.TrapStmt)
				ts.After = i + 1
				if fr.elseAt >= 0 {
					ts.Handler = fr.elseAt
					stmts[fr.elseAt].(*parser.HandlerStmt).After = i + 1
				} else {
					ts.Handler = -1
				}
			case *parser.ForStmt:
				if s.Body == nil {
					stack = append(stack, frame{kind: "FOR", index: i, elseAt: -1})
				}
			case *parser.EndForStmt:
				fr, err := popFrame(&stack, i, "FOR", "ENDFOR", lines)
				if err != nil {
					return err
				}
				fs := stmts[fr.index].(*parser.ForStmt)
				if s.Var != "" && s.Var != fs.Var {
					return fail(i, fmt.Sprintf("ENDFOR %s passt nicht zu %s", s.Var, fs.Var))
				}
				fs.After = i + 1
			case *parser.WhileStmt:
				if s.Body == nil {
					stack = append(stack, frame{kind: "WHILE", index: i, elseAt: -1})
				}
			case *parser.EndWhileStmt:
				fr, err := popFrame(&stack, i, "WHILE", "ENDWHILE", lines)
				if err != nil {
					return err
				}
				s.Head = fr.index
				stmts[fr.index].(*parser.WhileStmt).After = i + 1
			case *parser.ProcStmt:
				for _, fr := range stack {
					if fr.kind != "PROC" && fr.kind != "FUNC" {
						return fail(i, "PROC nur außerhalb von Schleifen, IF, CASE und TRAP")
					}
				}
				if _, ok := img.procs[s.Name]; ok {
					return fail(i, "Name "+s.Name+" ist schon vergeben")
				}
				if _, ok := labels[s.Name]; ok {
					return fail(i, "Name "+s.Name+" ist schon vergeben")
				}
				img.procs[s.Name] = &procInfo{
					ProcStmt: s, Start: i + 1, owner: img.procs[owner], image: img,
				}
				if s.File != nil {
					s.After = i + 1
					break
				}
				kind := "PROC"
				if s.IsFunc {
					kind = "FUNC"
				}
				stack = append(stack, frame{kind: kind, name: s.Name, index: i, elseAt: -1})
			case *parser.EndProcStmt:
				kind := "PROC"
				closer := "ENDPROC"
				if s.IsFunc {
					kind = "FUNC"
					closer = "ENDFUNC"
				}
				fr, err := popFrame(&stack, i, kind, closer, lines)
				if err != nil {
					return err
				}
				ps := stmts[fr.index].(*parser.ProcStmt)
				if s.Name != "" && s.Name != ps.Name {
					return fail(i, closer+" "+s.Name+" passt nicht zu "+ps.Name)
				}
				ps.End = i
				ps.After = i + 1
			case *parser.LabelStmt:
				if _, ok := labels[s.Name]; ok {
					return fail(i, "Marke "+s.Name+" ist schon vergeben")
				}
				if _, ok := img.procs[s.Name]; ok {
					return fail(i, "Name "+s.Name+" ist schon vergeben")
				}
				labels[s.Name] = struct {
					index int
					owner string
				}{index: i, owner: owner}
			case *parser.GotoStmt:
				gotos = append(gotos, s)
				gotoOwner = append(gotoOwner, owner)
			case *parser.DataStmt:
				for _, e := range s.Exprs {
					img.data = append(img.data, e)
					img.dataLine = append(img.dataLine, i)
				}
			case *parser.RestoreStmt:
				restores = append(restores, s)
				restoreLine = append(restoreLine, i)
			case *parser.RepeatStmt:
				stack = append(stack, frame{kind: "REPEAT", index: i, elseAt: -1})
			case *parser.UntilStmt:
				fr, err := popFrame(&stack, i, "REPEAT", "UNTIL", lines)
				if err != nil {
					return err
				}
				s.Head = fr.index
				s.After = i + 1
			case *parser.LoopStmt:
				stack = append(stack, frame{kind: "LOOP", index: i, elseAt: -1})
			case *parser.EndLoopStmt:
				fr, err := popFrame(&stack, i, "LOOP", "ENDLOOP", lines)
				if err != nil {
					return err
				}
				s.Head = fr.index
				stmts[fr.index].(*parser.LoopStmt).After = i + 1
			}
			if err := noteLeaf(nestedBody(st), i, owner, labels, img, lines, &gotos, &gotoOwner, &restores, &restoreLine); err != nil {
				return err
			}
		}
	}
	if len(stack) != 0 {
		fr := stack[len(stack)-1]
		open := map[string]string{
			"IF": "IF ohne ENDIF", "CASE": "CASE ohne ENDCASE", "TRAP": "TRAP ohne ENDTRAP",
			"FOR": "FOR ohne ENDFOR", "WHILE": "WHILE ohne ENDWHILE", "REPEAT": "REPEAT ohne UNTIL",
			"LOOP": "LOOP ohne ENDLOOP",
			"PROC": "PROC ohne ENDPROC", "FUNC": "FUNC ohne ENDFUNC",
		}
		msg := open[fr.kind]
		if msg == "" {
			msg = "Struktur nicht geschlossen"
		}
		return fail(fr.index, msg)
	}
	for i, g := range gotos {
		lab, ok := labels[g.Name]
		if !ok {
			return fmt.Errorf("Zeile %d: Marke %s fehlt", lines[indexOf(stmts, g)].Number, g.Name)
		}
		if lab.owner != gotoOwner[i] {
			return fmt.Errorf("Zeile %d: GOTO verlässt %s", lines[indexOf(stmts, g)].Number, regionName(gotoOwner[i]))
		}
		g.Target = lab.index
	}
	for i, r := range restores {
		if r.Label == "" {
			r.Pos = 0
			continue
		}
		lab, ok := labels[r.Label]
		if !ok {
			return fmt.Errorf("Zeile %d: Marke %s fehlt", lines[restoreLine[i]].Number, r.Label)
		}
		r.Pos = len(img.data)
		for d, line := range img.dataLine {
			if line > lab.index {
				r.Pos = d
				break
			}
		}
	}
	return nil
}

func matchFrame(stack []frame, i int, kind, closer string, lines []program.Line) (*frame, error) {
	if len(stack) == 0 {
		return nil, fmt.Errorf("Zeile %d: %s ohne %s", lines[i].Number, closer, openerName(closer))
	}
	top := &stack[len(stack)-1]
	if top.kind != kind {
		return nil, fmt.Errorf("Zeile %d: %s passt nicht zu %s in Zeile %d", lines[i].Number, closer, top.kind, lines[top.index].Number)
	}
	return top, nil
}

func popFrame(stack *[]frame, i int, kind, closer string, lines []program.Line) (frame, error) {
	top, err := matchFrame(*stack, i, kind, closer, lines)
	if err != nil {
		return frame{}, err
	}
	fr := *top
	*stack = (*stack)[:len(*stack)-1]
	return fr, nil
}

func procOwner(stack []frame) string {
	for i := len(stack) - 1; i >= 0; i-- {
		if stack[i].kind == "PROC" || stack[i].kind == "FUNC" {
			return stack[i].name
		}
	}
	return ""
}

func regionName(owner string) string {
	if owner == "" {
		return "das Hauptprogramm"
	}
	return owner
}

// linkContext prüft auch nicht ausgeführte Zweige und Kurzformen. Sequenzen
// sind bereits von expandLine in einzelne Anweisungen zerlegt worden.
func linkContext(st parser.Stmt, stack []frame, proc *procInfo) error {
	for body := nestedBody(st); body != nil; body = nestedBody(st) {
		st = body
	}
	switch s := st.(type) {
	case *parser.ExitStmt:
		for j := len(stack) - 1; j >= 0; j-- {
			if stack[j].kind == "LOOP" {
				s.Loop = stack[j].index
				return nil
			}
		}
		return fmt.Errorf("EXIT außerhalb von LOOP")
	case *parser.RetryStmt:
		for j := len(stack) - 1; j >= 0; j-- {
			if stack[j].kind == "TRAP" {
				if stack[j].elseAt >= 0 {
					return nil
				}
				break
			}
		}
		return fmt.Errorf("RETRY nur im HANDLER")
	case *parser.ImportStmt:
		if proc == nil || !proc.Closed {
			return fmt.Errorf("IMPORT nur in CLOSED")
		}
	case *parser.ReturnStmt:
		switch {
		case proc == nil:
			return fmt.Errorf("RETURN außerhalb einer Prozedur")
		case proc.IsFunc && s.Expr == nil:
			return fmt.Errorf("Funktion ohne Rückgabewert")
		case !proc.IsFunc && s.Expr != nil:
			return fmt.Errorf("Prozedur gibt keinen Wert zurück")
		}
	}
	return nil
}

func expandLine(st parser.Stmt) []parser.Stmt {
	if seq, ok := st.(*parser.SeqStmt); ok {
		return seq.Stmts
	}
	return []parser.Stmt{st}
}

func nestedBody(st parser.Stmt) parser.Stmt {
	switch s := st.(type) {
	case *parser.IfStmt:
		return s.Body
	case *parser.ForStmt:
		return s.Body
	case *parser.WhileStmt:
		return s.Body
	default:
		return nil
	}
}

// noteLeaf merkt GOTO, DATA, RESTORE und Marken an, die im Rumpf einer Kurzform stehen.
func noteLeaf(st parser.Stmt, i int, owner string, labels map[string]struct {
	index int
	owner string
}, img *programImage, lines []program.Line, gotos *[]*parser.GotoStmt, gotoOwner *[]string, restores *[]*parser.RestoreStmt, restoreLine *[]int) error {
	if st == nil {
		return nil
	}
	switch s := st.(type) {
	case *parser.IfStmt:
		if s.Body != nil {
			return noteLeaf(s.Body, i, owner, labels, img, lines, gotos, gotoOwner, restores, restoreLine)
		}
	case *parser.ForStmt:
		if s.Body != nil {
			return noteLeaf(s.Body, i, owner, labels, img, lines, gotos, gotoOwner, restores, restoreLine)
		}
	case *parser.WhileStmt:
		if s.Body != nil {
			return noteLeaf(s.Body, i, owner, labels, img, lines, gotos, gotoOwner, restores, restoreLine)
		}
	case *parser.SeqStmt:
		for _, sub := range s.Stmts {
			if err := noteLeaf(sub, i, owner, labels, img, lines, gotos, gotoOwner, restores, restoreLine); err != nil {
				return err
			}
		}
	case *parser.GotoStmt:
		*gotos = append(*gotos, s)
		*gotoOwner = append(*gotoOwner, owner)
	case *parser.DataStmt:
		for _, e := range s.Exprs {
			img.data = append(img.data, e)
			img.dataLine = append(img.dataLine, i)
		}
	case *parser.RestoreStmt:
		*restores = append(*restores, s)
		*restoreLine = append(*restoreLine, i)
	case *parser.LabelStmt:
		if _, ok := labels[s.Name]; ok {
			return fmt.Errorf("Zeile %d: Marke %s ist schon vergeben", lines[i].Number, s.Name)
		}
		if _, ok := img.procs[s.Name]; ok {
			return fmt.Errorf("Zeile %d: Name %s ist schon vergeben", lines[i].Number, s.Name)
		}
		labels[s.Name] = struct {
			index int
			owner string
		}{index: i, owner: owner}
	}
	return nil
}

func indexOf(stmts []parser.Stmt, g *parser.GotoStmt) int {
	for i, st := range stmts {
		if hasGoto(st, g) {
			return i
		}
	}
	return 0
}

func hasGoto(st parser.Stmt, g *parser.GotoStmt) bool {
	if st == nil {
		return false
	}
	if st == g {
		return true
	}
	switch s := st.(type) {
	case *parser.SeqStmt:
		for _, sub := range s.Stmts {
			if hasGoto(sub, g) {
				return true
			}
		}
	case *parser.IfStmt:
		return hasGoto(s.Body, g)
	case *parser.ForStmt:
		return hasGoto(s.Body, g)
	case *parser.WhileStmt:
		return hasGoto(s.Body, g)
	}
	return false
}

func openerName(closer string) string {
	switch closer {
	case "ENDIF", "ELIF", "ELSE":
		return "IF"
	case "ENDCASE", "WHEN", "OTHERWISE":
		return "CASE"
	case "ENDTRAP", "HANDLER":
		return "TRAP"
	case "ENDFOR":
		return "FOR"
	case "ENDWHILE":
		return "WHILE"
	case "UNTIL":
		return "REPEAT"
	case "ENDLOOP":
		return "LOOP"
	case "ENDPROC":
		return "PROC"
	case "ENDFUNC":
		return "FUNC"
	default:
		return "Anfang"
	}
}

func setCaseNext(stmts []parser.Stmt, fr *frame, next int) error {
	if len(fr.branches) == 0 && fr.elseAt < 0 {
		stmts[fr.index].(*parser.CaseStmt).Next = next
		return nil
	}
	if fr.elseAt >= 0 {
		return fmt.Errorf("intern: Verzweigung")
	}
	last := fr.branches[len(fr.branches)-1]
	stmts[last].(*parser.WhenStmt).Next = next
	return nil
}

func setNext(stmts []parser.Stmt, idx, next int) error {
	switch s := stmts[idx].(type) {
	case *parser.IfStmt:
		s.Next = next
	case *parser.ElifStmt:
		s.Next = next
	default:
		return fmt.Errorf("intern: Verzweigung")
	}
	return nil
}

func setAfter(stmts []parser.Stmt, idx, after int) error {
	switch s := stmts[idx].(type) {
	case *parser.IfStmt:
		s.After = after
	case *parser.ElifStmt:
		s.After = after
	default:
		return fmt.Errorf("intern: Verzweigung")
	}
	return nil
}
