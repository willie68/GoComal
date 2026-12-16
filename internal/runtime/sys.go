package runtime

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/willie68/gocomal/internal/parser"
	"github.com/willie68/gocomal/internal/tokenizer"
)

func (m *machine) useIO(out io.Writer, in io.Reader) {
	if out == nil {
		out = io.Discard
	}
	m.screen = out
	m.keyboard = in
	m.out = out
	m.in = in
	if m.env == nil {
		return
	}
	root := m.env.root()
	if root.selOut != nil {
		m.out = root.selOut
	}
	if root.selIn != nil {
		m.in = root.selIn
	}
}

func (e *Env) closeSelect() {
	if e == nil {
		return
	}
	e.closeSelIn()
	e.closeSelOut()
}

func (e *Env) closeSelIn() {
	if e.selIn != nil {
		e.selIn.Close()
		e.selIn = nil
	}
}

func (e *Env) closeSelOut() {
	if e.selOut != nil {
		e.selOut.Close()
		e.selOut = nil
	}
}

func (m *machine) evalString(e parser.Expr) (string, error) {
	v, err := m.eval(e)
	if err != nil {
		return "", err
	}
	if v.Kind != valStr {
		return "", fmt.Errorf("Zeichenkette erwartet")
	}
	return v.Str, nil
}

func (m *machine) doSelect(s *parser.SelectStmt) error {
	name, err := m.evalString(s.File)
	if err != nil {
		return err
	}
	root := m.env.root()
	if s.Input {
		if name == "" {
			root.closeSelIn()
			m.in = m.keyboard
			m.reader = nil
			return nil
		}
		f, err := os.Open(name)
		if err != nil {
			return fmt.Errorf("Datei %s fehlt", name)
		}
		root.closeSelIn()
		root.selIn = f
		m.in = f
		m.reader = nil
		return nil
	}
	if name == "" {
		root.closeSelOut()
		m.out = m.screen
		return nil
	}
	f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("Datei %s: %s", name, err.Error())
	}
	root.closeSelOut()
	root.selOut = f
	m.out = f
	return nil
}

func (m *machine) doDir(s *parser.DirStmt) error {
	spec := ""
	if s.Pattern != nil {
		var err error
		spec, err = m.evalString(s.Pattern)
		if err != nil {
			return err
		}
	}
	names, err := dirNames(spec)
	if err != nil {
		return err
	}
	for _, name := range names {
		fmt.Fprintln(m.out, name)
	}
	return nil
}

func dirNames(spec string) ([]string, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		spec = "*"
	} else if !strings.ContainsAny(spec, "*?[") {
		info, err := os.Stat(spec)
		if err == nil && info.IsDir() {
			spec = filepath.Join(spec, "*")
		}
	}
	matches, err := filepath.Glob(spec)
	if err != nil {
		return nil, fmt.Errorf("DIR: %s", err.Error())
	}
	names := make([]string, 0, len(matches))
	for _, match := range matches {
		base := filepath.Base(match)
		if base == "." || base == ".." {
			continue
		}
		names = append(names, base)
	}
	sort.Strings(names)
	return names, nil
}

func (m *machine) builtinDir() (Value, error) {
	wd, err := os.Getwd()
	if err != nil {
		return Value{}, fmt.Errorf("DIR$: %s", err.Error())
	}
	return Value{Kind: valStr, Str: wd}, nil
}

func (m *machine) doDelete(s *parser.DeleteStmt) error {
	name, err := m.evalString(s.Name)
	if err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("Dateiname fehlt")
	}
	info, err := os.Stat(name)
	if err != nil {
		return fmt.Errorf("Datei %s fehlt", name)
	}
	if info.IsDir() {
		return fmt.Errorf("%s ist ein Verzeichnis", name)
	}
	if err := os.Remove(name); err != nil {
		return fmt.Errorf("Datei %s: %s", name, err.Error())
	}
	return nil
}

func (m *machine) doOs(s *parser.OsStmt) error {
	line, err := m.evalString(s.Cmd)
	if err != nil {
		return err
	}
	if strings.TrimSpace(line) == "" {
		return fmt.Errorf("Befehl fehlt")
	}
	cmd := hostCommand(line)
	out, err := cmd.CombinedOutput()
	if len(out) > 0 {
		if _, werr := m.out.Write(out); werr != nil {
			return werr
		}
	}
	if err != nil {
		return fmt.Errorf("Befehl fehlgeschlagen")
	}
	return nil
}

func hostCommand(line string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.Command("cmd", "/c", line)
	}
	return exec.Command("sh", "-c", line)
}

func (m *machine) doPath(s *parser.PathStmt) error {
	path, err := m.evalString(s.Path)
	if err != nil {
		return err
	}
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("Pfad fehlt")
	}
	switch s.Op {
	case tokenizer.Chdir:
		if err := os.Chdir(path); err != nil {
			return fmt.Errorf("Verzeichnis %s fehlt", path)
		}
	case tokenizer.Mkdir:
		if err := os.Mkdir(path, 0o755); err != nil {
			return fmt.Errorf("Verzeichnis %s: %s", path, err.Error())
		}
	case tokenizer.Rmdir:
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("Verzeichnis %s fehlt", path)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s ist kein Verzeichnis", path)
		}
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("Verzeichnis %s: %s", path, err.Error())
		}
	default:
		return fmt.Errorf("unbekannter Pfadbefehl")
	}
	return nil
}

func (m *machine) doUnit(s *parser.UnitStmt) error {
	name, err := m.evalString(s.Name)
	if err != nil {
		return err
	}
	return m.env.root().setUnit(name)
}

func (e *Env) setUnit(name string) error {
	name = strings.ToUpper(strings.TrimSpace(name))
	if name == "" {
		return fmt.Errorf("Laufwerk fehlt")
	}
	if !strings.HasSuffix(name, ":") {
		return fmt.Errorf("Laufwerk erwartet")
	}
	if runtime.GOOS == "windows" {
		if err := os.Chdir(name); err != nil {
			return fmt.Errorf("Laufwerk %s fehlt", name)
		}
		return nil
	}
	e.unit = name
	return nil
}

func (e *Env) unitName() string {
	if runtime.GOOS != "windows" {
		if e.unit != "" {
			return e.unit
		}
		return "C:"
	}
	wd, err := os.Getwd()
	if err != nil {
		return "C:"
	}
	vol := filepath.VolumeName(wd)
	if vol == "" {
		return "C:"
	}
	return strings.ToUpper(vol)
}
