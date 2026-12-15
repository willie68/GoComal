package runtime

import (
	"errors"
	"fmt"
	"strings"

	"github.com/willie68/gocomal/internal/parser"
)

func (m *machine) invoke(name string, args []parser.Expr, asFunc bool) (Value, error) {
	proc, ok := m.procs[name]
	if !ok {
		if asFunc {
			return Value{}, fmt.Errorf("Funktion %s ist nicht definiert", name)
		}
		return Value{}, fmt.Errorf("Prozedur %s ist nicht definiert", name)
	}
	if asFunc && !proc.IsFunc {
		return Value{}, fmt.Errorf("%s ist eine Prozedur", name)
	}
	if !asFunc && proc.IsFunc {
		return Value{}, fmt.Errorf("%s ist eine Funktion", name)
	}
	if len(args) != len(proc.Params) {
		return Value{}, fmt.Errorf("%s: falsche Anzahl Parameter", name)
	}
	child, err := m.bindParams(proc, args)
	if err != nil {
		return Value{}, err
	}
	m.calls = append(m.calls, callFrame{
		env: m.env, fors: append([]forFrame(nil), m.fors...), jump: m.jump,
		proc: m.proc, ret: m.ret, hasRet: m.hasRet, retPC: m.retPC,
	})
	m.env = child
	m.fors = nil
	m.jump = false
	info := proc
	m.proc = &info
	m.hasRet = false
	pc := proc.Start
	for pc >= 0 && pc < proc.End && pc < len(m.stmts) {
		if m.escapeHit() {
			m.noteStop(pc)
			return Value{}, errEscape
		}
		m.leaveTraps(pc)
		next, err := m.execLine(pc)
		next, err = m.trap(pc, next, err)
		if errors.Is(err, errReturn) {
			if proc.IsFunc && !m.hasRet {
				m.popCall()
				return Value{}, &lineError{Line: m.lines[proc.End].Number, Err: fmt.Errorf("Funktion ohne RETURN")}
			}
			v := m.ret
			m.popCall()
			return v, nil
		}
		if err != nil {
			if errors.Is(err, errEscape) {
				if !m.paused {
					m.noteStop(pc)
				}
				return Value{}, err
			}
			if errors.Is(err, errStop) || errors.Is(err, errEnd) {
				if errors.Is(err, errStop) {
					m.noteStop(pc + 1)
				}
				return Value{}, err
			}
			m.popCall()
			var le *lineError
			if errors.As(err, &le) {
				return Value{}, err
			}
			return Value{}, &lineError{Line: m.lines[pc].Number, Err: err}
		}
		pc = next
	}
	if proc.IsFunc && !m.hasRet {
		line := proc.End
		if line >= len(m.lines) {
			line = len(m.lines) - 1
		}
		m.popCall()
		return Value{}, &lineError{Line: m.lines[line].Number, Err: fmt.Errorf("Funktion ohne RETURN")}
	}
	m.popCall()
	return Value{}, nil
}

func (m *machine) bindParams(proc procInfo, args []parser.Expr) (*Env, error) {
	e := &Env{
		vars:   map[string]*slot{},
		local:  map[string]bool{},
		param:  map[string]bool{},
		parent: m.env,
		closed: proc.Closed,
	}
	for i, par := range proc.Params {
		name := strings.ToUpper(par.Name)
		var bound *slot
		var err error
		if par.Ref || par.Array {
			bound, err = m.paramSlot(args[i], par)
		} else {
			v, ev := m.eval(args[i])
			if ev != nil {
				return nil, ev
			}
			v, err = coerce(name, v)
			if err != nil {
				return nil, err
			}
			bound = &slot{val: v, maxStr: maxStr}
		}
		if err != nil {
			return nil, err
		}
		e.vars[name] = bound
		e.local[name] = true
		e.param[name] = true
	}
	return e, nil
}

func (m *machine) paramSlot(arg parser.Expr, par parser.Param) (*slot, error) {
	var argName string
	switch x := arg.(type) {
	case *parser.VarExpr:
		if par.Array {
			return nil, fmt.Errorf("%s: Feld erwartet", par.Name)
		}
		argName = x.Name
	case *parser.ApplyExpr:
		if !par.Array || len(x.Args) != 0 {
			return nil, fmt.Errorf("Variable erwartet")
		}
		argName = x.Name
	default:
		if par.Ref {
			return nil, fmt.Errorf("Variable erwartet")
		}
		return nil, fmt.Errorf("%s: Feld erwartet", par.Name)
	}
	if typeSuffix(par.Name) != typeSuffix(argName) {
		return nil, fmt.Errorf("%s: Typ passt nicht", par.Name)
	}
	s, ok := m.env.find(strings.ToUpper(argName))
	if !ok {
		return nil, fmt.Errorf("Variable %s ist nicht definiert", strings.ToUpper(argName))
	}
	if par.Array && s.arr == nil {
		return nil, fmt.Errorf("%s ist kein Feld", strings.ToUpper(argName))
	}
	if !par.Array && s.arr != nil {
		return nil, fmt.Errorf("%s: () erwartet", strings.ToUpper(argName))
	}
	if par.Ref {
		return s, nil
	}
	return cloneSlot(s), nil
}

func typeSuffix(name string) string {
	name = strings.ToUpper(name)
	switch {
	case strings.HasSuffix(name, "$"):
		return "$"
	case strings.HasSuffix(name, "#"):
		return "#"
	default:
		return ""
	}
}

func cloneSlot(s *slot) *slot {
	n := &slot{val: s.val, maxStr: s.maxStr}
	if s.arr != nil {
		elems := make([]Value, len(s.arr.elems))
		copy(elems, s.arr.elems)
		dims := make([]bound, len(s.arr.dims))
		copy(dims, s.arr.dims)
		n.arr = &arrayVal{dims: dims, elems: elems}
	}
	return n
}

func (m *machine) doImport(s *parser.ImportStmt) error {
	if m.proc == nil || !m.env.closed {
		return fmt.Errorf("IMPORT nur in CLOSED")
	}
	home := m.env.parent
	if home != nil {
		home = home.home()
	}
	if home == nil {
		return fmt.Errorf("IMPORT nur in CLOSED")
	}
	for _, item := range s.Items {
		name := strings.ToUpper(item.Name)
		if m.env.param[name] {
			return fmt.Errorf("%s ist ein Parameter", name)
		}
		slot, ok := home.vars[name]
		if !ok {
			return fmt.Errorf("Variable %s ist nicht definiert", name)
		}
		if item.Array && slot.arr == nil {
			return fmt.Errorf("%s ist kein Feld", name)
		}
		if !item.Array && slot.arr != nil {
			return fmt.Errorf("%s: () erwartet", name)
		}
		m.env.local[name] = true
		m.env.vars[name] = slot
	}
	return nil
}

func (m *machine) doReturn(s *parser.ReturnStmt) error {
	if m.proc == nil {
		return fmt.Errorf("RETURN außerhalb einer Prozedur")
	}
	if m.proc.IsFunc {
		if s.Expr == nil {
			return fmt.Errorf("Funktion ohne Rückgabewert")
		}
		v, err := m.eval(s.Expr)
		if err != nil {
			return err
		}
		v, err = coerce(m.proc.Name, v)
		if err != nil {
			return err
		}
		m.ret = v
		m.hasRet = true
		return errReturn
	}
	if s.Expr != nil {
		return fmt.Errorf("Prozedur gibt keinen Wert zurück")
	}
	return errReturn
}
