package runtime

import (
	"fmt"

	"github.com/willie68/gocomal/internal/parser"
	"github.com/willie68/gocomal/internal/program"
)

func (stub *procInfo) isStatic() bool {
	_, literal := stub.File.(*parser.StringExpr)
	return stub.Static || !stub.Dynamic && literal
}

// Jedes Modul behält seinen eigenen Code und seine lokalen Sprungziele.
// Nur STATIC hält eine Referenz über den Aufruf hinaus.
func (m *machine) loadExternal(stub *procInfo) (*procInfo, error) {
	if cached := m.modules[stub]; cached != nil {
		return cached, nil
	}
	file, err := m.evalString(stub.File)
	if err != nil {
		return nil, err
	}
	if file == "" {
		return nil, fmt.Errorf("Dateiname fehlt")
	}
	lines, err := readModule(file)
	if err != nil {
		return nil, err
	}
	img, err := compile(lines)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if len(img.data) > 0 {
		return nil, fmt.Errorf("%s: EXTERNAL ohne DATA", file)
	}
	top, err := soleRoutine(img)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if top.Name != stub.Name {
		return nil, fmt.Errorf("%s: Name passt nicht", stub.Name)
	}
	if top.IsFunc != stub.IsFunc {
		return nil, fmt.Errorf("%s: Art passt nicht", stub.Name)
	}
	if stub.Listed && !paramsMatch(stub.Params, top.Params) {
		return nil, fmt.Errorf("%s: Parameter passen nicht", stub.Name)
	}
	if stub.isStatic() {
		m.modules[stub] = top
	}
	return top, nil
}

func readModule(path string) ([]program.Line, error) {
	if program.IsBinaryPath(path) {
		return program.ReadBinary(path)
	}
	return program.ParseFile(path)
}

func soleRoutine(img *programImage) (*procInfo, error) {
	var top *procInfo
	for _, proc := range img.procs {
		if proc.owner != nil {
			continue
		}
		if top != nil || proc.File != nil {
			return nil, fmt.Errorf("nur eine Routine")
		}
		top = proc
	}
	if top == nil {
		return nil, fmt.Errorf("nur eine Routine")
	}
	for i, st := range img.stmts {
		if st == nil {
			continue
		}
		if i < top.Start-1 || i > top.End {
			return nil, fmt.Errorf("nur eine Routine")
		}
	}
	return top, nil
}

func paramsMatch(stub, file []parser.Param) bool {
	if len(stub) != len(file) {
		return false
	}
	for i := range stub {
		a, b := stub[i], file[i]
		if a.Ref != b.Ref || a.Array != b.Array || a.NamePass != b.NamePass || a.Proc != b.Proc || a.Func != b.Func {
			return false
		}
		if typeSuffix(a.Name) != typeSuffix(b.Name) {
			return false
		}
	}
	return true
}
