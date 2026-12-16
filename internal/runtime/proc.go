package runtime

import (
	"errors"
	"fmt"
	"strings"

	"github.com/willie68/gocomal/internal/parser"
)

// Auch als PROC-/FUNC-Parameter behält eine Routine den konkreten Aufruf
// ihrer umschließenden Routine als Definitionsumgebung.
type routine struct {
	*procInfo
	lexical *Env
}

func (m *machine) resolveCall(name string) (routine, bool) {
	name = strings.ToUpper(name)
	for e := m.env; e != nil; e = e.parent {
		if t, ok := e.routines[name]; ok {
			return t, true
		}
		if e.closed {
			break
		}
	}
	for e := m.env; e != nil; e = e.lexical {
		img := m.main
		if e.proc != nil {
			img = e.proc.image
		}
		if proc := img.procs[name]; proc != nil && proc.owner == e.proc {
			return routine{proc, e}, true
		}
	}
	return routine{}, false
}

func (m *machine) readScalar(name string) (Value, error) {
	s, err := m.env.scalar(name)
	if err != nil {
		return Value{}, err
	}
	if s.nameExpr != nil {
		return m.evalName(s)
	}
	return s.val, nil
}

func (m *machine) evalName(s *slot) (Value, error) {
	saved := m.env
	m.env = s.nameEnv
	defer func() { m.env = saved }()
	v, err := m.eval(s.nameExpr)
	if err != nil {
		return Value{}, err
	}
	return coerce(s.nameFor, v)
}

func (m *machine) invoke(name string, args []parser.Expr, asFunc bool) (Value, error) {
	target, ok := m.resolveCall(name)
	if !ok {
		if asFunc {
			return Value{}, fmt.Errorf("Funktion %s ist nicht definiert", name)
		}
		return Value{}, fmt.Errorf("Prozedur %s ist nicht definiert", name)
	}
	proc := target.procInfo
	if proc.File != nil {
		loaded, err := m.loadExternal(proc)
		if err != nil {
			return Value{}, err
		}
		proc = loaded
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
	child, err := m.bindParams(proc, target.lexical, args)
	if err != nil {
		return Value{}, err
	}
	m.calls = append(m.calls, callFrame{
		env: m.env, fors: m.fors, cases: m.cases, traps: m.traps, jump: m.jump,
		modules: m.modules, ret: m.ret, hasRet: m.hasRet, retPC: m.retPC,
	})
	if target.File != nil && !target.isStatic() {
		// Erst innerhalb von DYNAMIC geladene STATIC-Module leben nur bis
		// zur Rückkehr aus diesem Aufruf, auch bei STOP und CON.
		local := make(map[*procInfo]*procInfo, len(m.modules))
		for stub, loaded := range m.modules {
			local[stub] = loaded
		}
		m.modules = local
	}
	m.env = child
	m.fors = nil
	m.cases = nil
	m.traps = nil
	m.jump = false
	m.hasRet = false
	pc := proc.Start
	for pc >= 0 && pc < proc.End {
		if m.escapeHit() {
			m.noteStop(pc)
			return Value{}, errEscape
		}
		next, err := m.execLine(pc)
		next, err = m.trap(pc, next, err)
		if errors.Is(err, errReturn) {
			if proc.IsFunc && !m.hasRet {
				m.popCall()
				return Value{}, &lineError{Line: proc.image.lines[proc.End].Number, Err: fmt.Errorf("Funktion ohne RETURN")}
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
			return Value{}, &lineError{Line: proc.image.lines[pc].Number, Err: err}
		}
		pc = next
	}
	if proc.IsFunc && !m.hasRet {
		m.popCall()
		return Value{}, &lineError{Line: proc.image.lines[proc.End].Number, Err: fmt.Errorf("Funktion ohne RETURN")}
	}
	m.popCall()
	return Value{}, nil
}

func (m *machine) bindParams(proc *procInfo, lexical *Env, args []parser.Expr) (*Env, error) {
	e := &Env{
		name:     proc.Name,
		vars:     map[string]*slot{},
		local:    map[string]bool{},
		param:    map[string]bool{},
		routines: map[string]routine{},
		parent:   m.env,
		lexical:  lexical,
		proc:     proc,
		closed:   proc.Closed,
	}
	for i, par := range proc.Params {
		name := strings.ToUpper(par.Name)
		if par.Proc || par.Func {
			target, err := m.routineArg(args[i], par)
			if err != nil {
				return nil, err
			}
			e.routines[name] = target
			e.local[name] = true
			e.param[name] = true
			continue
		}
		if par.NamePass {
			e.vars[name] = &slot{nameExpr: args[i], nameEnv: m.env, nameFor: name, maxStr: maxStr}
			e.local[name] = true
			e.param[name] = true
			continue
		}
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

func (m *machine) routineArg(arg parser.Expr, par parser.Param) (routine, error) {
	var id string
	switch x := arg.(type) {
	case *parser.VarExpr:
		id = strings.ToUpper(x.Name)
	case *parser.ApplyExpr:
		if len(x.Args) != 0 {
			if par.Func {
				return routine{}, fmt.Errorf("Funktion erwartet")
			}
			return routine{}, fmt.Errorf("Prozedur erwartet")
		}
		id = strings.ToUpper(x.Name)
	default:
		if par.Func {
			return routine{}, fmt.Errorf("Funktion erwartet")
		}
		return routine{}, fmt.Errorf("Prozedur erwartet")
	}
	proc, ok := m.resolveCall(id)
	if !ok {
		if par.Func {
			return routine{}, fmt.Errorf("Funktion %s ist nicht definiert", id)
		}
		return routine{}, fmt.Errorf("Prozedur %s ist nicht definiert", id)
	}
	if par.Proc && proc.IsFunc {
		return routine{}, fmt.Errorf("%s ist eine Funktion", id)
	}
	if par.Func && !proc.IsFunc {
		return routine{}, fmt.Errorf("%s ist eine Prozedur", id)
	}
	if par.Func && typeSuffix(par.Name) != typeSuffix(proc.Name) {
		return routine{}, fmt.Errorf("%s: Typ passt nicht", par.Name)
	}
	return proc, nil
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
	if m.env.proc == nil || !m.env.closed {
		return fmt.Errorf("IMPORT nur in CLOSED")
	}
	var home *Env
	if s.From != "" {
		want := strings.ToUpper(s.From)
		for e := m.env.parent; e != nil; e = e.parent {
			if strings.ToUpper(e.name) == want {
				home = e
				break
			}
		}
		if home == nil {
			return fmt.Errorf("Umgebung %s fehlt", want)
		}
	} else {
		home = m.env.lexical.home()
		if home == nil {
			return fmt.Errorf("IMPORT nur in CLOSED")
		}
	}
	for _, item := range s.Items {
		name := strings.ToUpper(item.Name)
		if m.env.param[name] {
			return fmt.Errorf("%s ist ein Parameter", name)
		}
		slot, ok := home.find(name)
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
	if m.env.proc == nil {
		return fmt.Errorf("RETURN außerhalb einer Prozedur")
	}
	if m.env.proc.IsFunc {
		if s.Expr == nil {
			return fmt.Errorf("Funktion ohne Rückgabewert")
		}
		v, err := m.eval(s.Expr)
		if err != nil {
			return err
		}
		v, err = coerce(m.env.proc.Name, v)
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
