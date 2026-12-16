package runtime

import (
	"errors"
	"fmt"
	"io"

	"github.com/willie68/gocomal/internal/parser"
)

type callFrame struct {
	env     *Env
	fors    []forFrame
	cases   []caseFrame
	traps   []trapFrame
	jump    bool
	modules map[*procInfo]*procInfo
	ret     Value
	hasRet  bool
	retPC   int
}

type trapFrame struct {
	handler  int
	after    int
	body     int
	handling bool
}

type continuation struct {
	pc      int
	main    *programImage
	modules map[*procInfo]*procInfo
	dataPos int
	env     *Env
	fors    []forFrame
	cases   []caseFrame
	traps   []trapFrame
	calls   []callFrame
	jump    bool
	col     int
	errText string
	errLine int
	errCode int
	escOn   bool
}

// DropCont verwirft eine Unterbrechung. Programmänderungen machen CON unmöglich.
func (e *Env) DropCont() {
	if e != nil {
		e.cont = nil
	}
}

func (m *machine) noteStop(pc int) {
	if !m.paused {
		m.pauseAt = pc
		m.paused = true
	}
}

func (m *machine) popCall() int {
	last := len(m.calls) - 1
	fr := m.calls[last]
	m.calls[last] = callFrame{}
	m.calls = m.calls[:last]
	m.env = fr.env
	m.fors = fr.fors
	m.cases = fr.cases
	m.traps = fr.traps
	m.jump = fr.jump
	m.modules = fr.modules
	m.ret = fr.ret
	m.hasRet = fr.hasRet
	m.retPC = fr.retPC
	return fr.retPC
}

// EXIT, GOTO und Fehler können die Blockenden überspringen. Nur die
// Zustände der Blöcke behalten, deren Rumpf das Sprungziel enthält.
func (m *machine) leaveBlocks(pc int) {
	for len(m.fors) > 0 {
		top := m.fors[len(m.fors)-1]
		if pc > top.head && pc < top.after {
			break
		}
		m.fors = m.fors[:len(m.fors)-1]
	}
	for len(m.cases) > 0 {
		top := m.cases[len(m.cases)-1]
		if pc > top.head && pc < top.after {
			break
		}
		m.cases = m.cases[:len(m.cases)-1]
	}
	for len(m.traps) > 0 {
		top := m.traps[len(m.traps)-1]
		if pc >= top.body && pc < top.after {
			break
		}
		m.traps = m.traps[:len(m.traps)-1]
	}
}

func (m *machine) run(pc int) error {
	disarm := armEscape()
	defer disarm()
	clearEscape()
	for pc >= 0 && pc < len(m.image().stmts) {
		if m.escapeHit() {
			m.noteStop(pc)
			m.saveCont()
			return nil
		}
		next, err := m.execLine(pc)
		next, err = m.trap(pc, next, err)
		if errors.Is(err, errReturn) {
			if len(m.calls) == 0 {
				return fmt.Errorf("RETURN außerhalb einer Prozedur")
			}
			pc = m.popCall()
			continue
		}
		if err != nil {
			if errors.Is(err, errEscape) {
				if !m.paused {
					m.noteStop(pc)
				}
				m.saveCont()
				return nil
			}
			if errors.Is(err, errStop) {
				m.noteStop(pc + 1)
				m.saveCont()
				return nil
			}
			if errors.Is(err, errEnd) {
				m.env.cont = nil
				return nil
			}
			var le *lineError
			if !errors.As(err, &le) {
				le = &lineError{Line: m.image().lines[pc].Number, Err: err}
			}
			// Nach CON gibt es für die unterbrochenen Aufrufe keinen
			// Go-Aufrufstapel mehr. Den Fehler wie in invoke weiterreichen.
			for len(m.calls) > 0 && err != nil {
				pc = m.popCall() - 1
				next, err = m.trap(pc, pc+1, le)
			}
			if err != nil {
				m.noteStop(pc)
				m.saveCont()
				return le
			}
		}
		pc = next
	}
	m.env.cont = nil
	return nil
}

func (m *machine) trap(pc, next int, err error) (int, error) {
	if err == nil || errors.Is(err, errStop) || errors.Is(err, errEnd) || errors.Is(err, errReturn) || errors.Is(err, errEscape) {
		return next, err
	}
	var gs *gotoSignal
	if errors.As(err, &gs) {
		return next, err
	}
	var rs *retrySignal
	if errors.As(err, &rs) {
		return next, err
	}
	// Ein Fehler im HANDLER gehört zum nächsten äußeren TRAP.
	for len(m.traps) > 0 && m.traps[len(m.traps)-1].handling {
		m.traps = m.traps[:len(m.traps)-1]
	}
	if len(m.traps) == 0 {
		return next, err
	}
	top := &m.traps[len(m.traps)-1]
	msg := err.Error()
	line := m.image().lines[pc].Number
	var le *lineError
	if errors.As(err, &le) {
		msg = le.Err.Error()
		line = le.Line
	}
	m.errText = msg
	m.errLine = line
	m.errCode = 1
	if top.handler < 0 {
		after := top.after
		m.traps = m.traps[:len(m.traps)-1]
		return after, nil
	}
	top.handling = true
	return top.handler + 1, nil
}

func (m *machine) execTrap(pc int, s *parser.TrapStmt) (int, error) {
	if s.After < 0 {
		return 0, fmt.Errorf("unvollständige Anweisung")
	}
	m.traps = append(m.traps, trapFrame{
		handler: s.Handler, after: s.After, body: pc + 1,
	})
	return pc + 1, nil
}

func (m *machine) execHandler(s *parser.HandlerStmt) (int, error) {
	if s.After < 0 || len(m.traps) == 0 {
		return 0, fmt.Errorf("unvollständige Anweisung")
	}
	m.traps = m.traps[:len(m.traps)-1]
	return s.After, nil
}

func (m *machine) execEndTrap() (int, error) {
	if len(m.traps) > 0 {
		m.traps = m.traps[:len(m.traps)-1]
	}
	return m.retPC, nil
}

type retrySignal struct {
	target int
}

func (r *retrySignal) Error() string { return "RETRY" }

func (m *machine) execRetry() (int, error) {
	if len(m.traps) == 0 || !m.traps[len(m.traps)-1].handling {
		return 0, fmt.Errorf("RETRY nur im HANDLER")
	}
	top := &m.traps[len(m.traps)-1]
	top.handling = false
	return top.body, nil
}

func (m *machine) saveCont() {
	c := &continuation{
		pc:      m.pauseAt,
		main:    m.main,
		modules: m.modules,
		dataPos: m.dataPos,
		env:     m.env,
		fors:    append([]forFrame(nil), m.fors...),
		cases:   append([]caseFrame(nil), m.cases...),
		traps:   append([]trapFrame(nil), m.traps...),
		calls:   append([]callFrame(nil), m.calls...),
		jump:    m.jump,
		col:     m.col,
		errText: m.errText,
		errLine: m.errLine,
		errCode: m.errCode,
		escOn:   m.escOn,
	}
	m.env.root().cont = c
}

// Continue setzt ein mit STOP oder einem nicht abgefangenen Fehler unterbrochenes Programm fort.
// Nach STOP geht es in der nächsten Zeile weiter, nach einem Fehler in der fehlerhaften Zeile.
func Continue(env *Env, out io.Writer, in io.Reader) error {
	if env == nil || env.cont == nil {
		return fmt.Errorf("kein unterbrochenes Programm")
	}
	c := env.cont
	env.cont = nil
	if out == nil {
		out = io.Discard
	}
	m := &machine{
		main: c.main, modules: c.modules, dataPos: c.dataPos,
		env: c.env, fors: c.fors, cases: c.cases, traps: c.traps, calls: c.calls,
		jump: c.jump, col: c.col, errText: c.errText, errLine: c.errLine,
		errCode: c.errCode, escOn: c.escOn, out: out, in: in,
	}
	return m.run(c.pc)
}
