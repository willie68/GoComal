package runtime

import (
	"fmt"
	"reflect"
	"sort"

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
	source *program.Program // Programmspeicher des Hauptprogramms, auch nach CON.
	lines  []program.Line
	stmts  []parser.Stmt
	procs  map[string]*procInfo
	data   []parser.Expr
}

// link prüft Anweisungskontexte, verknüpft Blöcke und löst Marken auf.
func link(img *programImage) error {
	lines, stmts := img.lines, img.stmts
	img.procs = map[string]*procInfo{}
	var stack []frame
	type label struct {
		index int
		owner string
	}
	type gotoRef struct {
		stmt  *parser.GotoStmt
		index int
		owner string
	}
	type restoreRef struct {
		stmt  *parser.RestoreStmt
		index int
	}
	type dataRef struct {
		index int
		pos   int
	}
	labels := make(map[string]label)
	var gotos []gotoRef
	var restores []restoreRef
	var data []dataRef
	fail := func(i int, msg string) error {
		return fmt.Errorf("Zeile %d: %s", lines[i].Number, msg)
	}
	for i, st := range stmts {
		owner := procOwner(stack)
		linkStmt := func(st parser.Stmt) error {
			if err := linkContext(st, stack, img.procs[owner]); err != nil {
				return fail(i, err.Error())
			}
			switch s := st.(type) {
			case *parser.IfStmt:
				stack = append(stack, frame{kind: "IF", index: i, branches: []int{i}, elseAt: -1})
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
				stack = append(stack, frame{kind: "FOR", index: i, elseAt: -1})
			case *parser.EndForStmt:
				fr, err := popFrame(&stack, i, "FOR", "ENDFOR", lines)
				if err != nil {
					return err
				}
				fs := stmts[fr.index].(*parser.ForStmt)
				// Die Angabe hinter NEXT ist eine Beschriftung, kein zweiter
				// Zugriff: Indexausdrücke niemals zur Prüfung ausführen.
				if s.Target.Name != "" && !reflect.DeepEqual(s.Target, fs.Target) {
					return fail(i, fmt.Sprintf("ENDFOR %s passt nicht zu FOR %s (Name oder Index)", s.Target.Name, fs.Target.Name))
				}
				fs.After = i + 1
			case *parser.WhileStmt:
				stack = append(stack, frame{kind: "WHILE", index: i, elseAt: -1})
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
				labels[s.Name] = label{index: i, owner: owner}
			case *parser.GotoStmt:
				gotos = append(gotos, gotoRef{stmt: s, index: i, owner: owner})
			case *parser.DataStmt:
				data = append(data, dataRef{index: i, pos: len(img.data)})
				img.data = append(img.data, s.Exprs...)
			case *parser.RestoreStmt:
				restores = append(restores, restoreRef{stmt: s, index: i})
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
			return nil
		}
		if err := walkLine(st, linkStmt); err != nil {
			return err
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
	for _, ref := range gotos {
		g := ref.stmt
		lab, ok := labels[g.Name]
		if !ok {
			return fail(ref.index, "Marke "+g.Name+" fehlt")
		}
		if lab.owner != ref.owner {
			return fail(ref.index, "GOTO verlässt "+regionName(ref.owner))
		}
		g.Target = lab.index
	}
	for _, ref := range restores {
		r := ref.stmt
		if r.Label == "" {
			r.Pos = 0
			continue
		}
		lab, ok := labels[r.Label]
		if !ok {
			return fail(ref.index, "Marke "+r.Label+" fehlt")
		}
		// RESTORE beginnt mit dem ersten DATA nach der gesamten Markenzeile.
		d := sort.Search(len(data), func(d int) bool { return data[d].index > lab.index })
		r.Pos = len(img.data)
		if d < len(data) {
			r.Pos = data[d].pos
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

// linkContext prüft auch nicht ausgeführte Zweige.
func linkContext(st parser.Stmt, stack []frame, proc *procInfo) error {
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

// walkLine besucht die Blätter in Quellreihenfolge. Nur die Langformen
// von IF, FOR und WHILE öffnen selbst einen Block.
func walkLine(st parser.Stmt, visit func(parser.Stmt) error) error {
	switch s := st.(type) {
	case *parser.IfStmt:
		if s.Body != nil {
			return walkLine(s.Body, visit)
		}
	case *parser.ForStmt:
		if s.Body != nil {
			return walkLine(s.Body, visit)
		}
	case *parser.WhileStmt:
		if s.Body != nil {
			return walkLine(s.Body, visit)
		}
	case *parser.SeqStmt:
		for _, sub := range s.Stmts {
			if err := walkLine(sub, visit); err != nil {
				return err
			}
		}
		return nil
	}
	return visit(st)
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
