package runtime

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/willie68/gocomal/internal/parser"
)

// comalFile ist eine sequentielle Textdatei. Jeder Wert steht in einer eigenen Zeile.
// Der Lesezeiger rückt nur bei READ FILE vor, der Schreibzeiger steht nach dem letzten geschriebenen Wert.
type comalFile struct {
	f     *os.File
	write bool
	lines []string
	pos   int
}

// CloseFiles schließt alle offenen Dateien.
func (e *Env) CloseFiles() {
	if e == nil {
		return
	}
	root := e.root()
	for _, f := range root.files {
		if f.f != nil {
			f.f.Close()
		}
	}
	root.files = nil
}

func (m *machine) doOpen(s *parser.OpenStmt) error {
	n, err := m.fileNumber(s.File)
	if err != nil {
		return err
	}
	name, err := m.eval(s.Name)
	if err != nil {
		return err
	}
	if name.Kind != valStr {
		return fmt.Errorf("Dateiname: Zeichenkette erwartet")
	}
	if name.Str == "" {
		return fmt.Errorf("Dateiname fehlt")
	}
	root := m.env.root()
	if root.files == nil {
		root.files = map[int]*comalFile{}
	}
	if _, ok := root.files[n]; ok {
		return fmt.Errorf("Datei %d ist schon offen", n)
	}
	var f *os.File
	if s.Write {
		f, err = os.Create(name.Str)
	} else {
		f, err = os.Open(name.Str)
	}
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("Datei %s: nicht gefunden", name.Str)
		}
		return fmt.Errorf("Datei %s: %w", name.Str, err)
	}
	cf := &comalFile{f: f, write: s.Write}
	if !s.Write {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			cf.lines = append(cf.lines, sc.Text())
		}
		if err := sc.Err(); err != nil {
			f.Close()
			return fmt.Errorf("Datei %s: %w", name.Str, err)
		}
	}
	root.files[n] = cf
	return nil
}

func (m *machine) doClose(s *parser.CloseStmt) error {
	if len(s.Files) == 0 {
		m.env.CloseFiles()
		return nil
	}
	for _, e := range s.Files {
		n, err := m.fileNumber(e)
		if err != nil {
			return err
		}
		if err := m.closeFile(n); err != nil {
			return err
		}
	}
	return nil
}

func (m *machine) closeFile(n int) error {
	root := m.env.root()
	f := root.files[n]
	if f == nil {
		return fmt.Errorf("Datei %d ist nicht offen", n)
	}
	err := f.f.Close()
	delete(root.files, n)
	if err != nil {
		return fmt.Errorf("Datei %d: %w", n, err)
	}
	return nil
}

func (m *machine) doReadFile(s *parser.ReadFileStmt) error {
	f, err := m.openFile(s.File, false)
	if err != nil {
		return err
	}
	for _, lv := range s.Vars {
		if err := m.readInto(f, lv); err != nil {
			return err
		}
	}
	return nil
}

func (m *machine) doWriteFile(s *parser.WriteStmt) error {
	f, err := m.openFile(s.File, true)
	if err != nil {
		return err
	}
	for _, lv := range s.Vars {
		if err := m.writeFrom(f, lv); err != nil {
			return err
		}
	}
	return nil
}

func (m *machine) builtinEof(v Value) (Value, error) {
	n, err := fileNum(v)
	if err != nil {
		return Value{}, err
	}
	f := m.env.root().files[n]
	if f == nil {
		return Value{}, fmt.Errorf("Datei %d ist nicht offen", n)
	}
	end := 0
	if f.pos >= len(f.lines) {
		end = 1
	}
	return Value{Kind: valInt, Int: int64(end)}, nil
}

func (m *machine) fileNumber(e parser.Expr) (int, error) {
	v, err := m.eval(e)
	if err != nil {
		return 0, err
	}
	return fileNum(v)
}

func fileNum(v Value) (int, error) {
	n, err := wholeExact(v)
	if err != nil {
		return 0, err
	}
	if n < 1 || n > 32767 {
		return 0, fmt.Errorf("Dateinummer außerhalb")
	}
	return int(n), nil
}

func (m *machine) openFile(e parser.Expr, writing bool) (*comalFile, error) {
	n, err := m.fileNumber(e)
	if err != nil {
		return nil, err
	}
	f := m.env.root().files[n]
	if f == nil {
		return nil, fmt.Errorf("Datei %d ist nicht offen", n)
	}
	if writing && !f.write {
		return nil, fmt.Errorf("Datei %d ist nur zum Lesen offen", n)
	}
	return f, nil
}

func (m *machine) readInto(f *comalFile, lv parser.LValue) error {
	name := strings.ToUpper(lv.Name)
	if len(lv.Index) == 0 && lv.Sub == nil {
		if s, ok := m.env.find(name); ok && s.arr != nil {
			limit := s.maxStr
			if limit <= 0 {
				limit = maxStr
			}
			for i := range s.arr.elems {
				v, err := f.readValue()
				if err != nil {
					return err
				}
				val, err := coerceLimit(name, v, limit)
				if err != nil {
					return err
				}
				s.arr.elems[i] = val
			}
			return nil
		}
	}
	v, err := f.readValue()
	if err != nil {
		return err
	}
	return m.assign(lv, v)
}

func (m *machine) writeFrom(f *comalFile, lv parser.LValue) error {
	name := strings.ToUpper(lv.Name)
	if lv.Sub != nil {
		var ix []int
		var err error
		if len(lv.Index) > 0 {
			ix, err = m.intArgs(lv.Index)
			if err != nil {
				return err
			}
		}
		v, err := m.substr(name, ix, lv.Sub.Start, lv.Sub.End)
		if err != nil {
			return err
		}
		return f.writeValue(v)
	}
	if len(lv.Index) > 0 {
		ix, err := m.intArgs(lv.Index)
		if err != nil {
			return err
		}
		v, err := m.env.getIndex(name, ix)
		if err != nil {
			return err
		}
		return f.writeValue(v)
	}
	s, ok := m.env.find(name)
	if !ok {
		return fmt.Errorf("Variable %s ist nicht definiert", name)
	}
	if s.arr != nil {
		for _, el := range s.arr.elems {
			if err := f.writeValue(el); err != nil {
				return err
			}
		}
		return nil
	}
	return f.writeValue(s.val)
}

func (f *comalFile) readValue() (Value, error) {
	if f.pos >= len(f.lines) {
		return Value{}, fmt.Errorf("Dateiende")
	}
	line := f.lines[f.pos]
	f.pos++
	if strings.HasPrefix(line, `"`) {
		s, err := decodeString(line)
		if err != nil {
			return Value{}, err
		}
		return Value{Kind: valStr, Str: s}, nil
	}
	if strings.ContainsAny(line, ".eE") {
		n, err := strconv.ParseFloat(line, 64)
		if err != nil {
			return Value{}, fmt.Errorf("Datei beschädigt")
		}
		return Value{Kind: valFloat, Float: n}, nil
	}
	n, err := strconv.ParseInt(line, 10, 64)
	if err != nil {
		return Value{}, fmt.Errorf("Datei beschädigt")
	}
	return Value{Kind: valInt, Int: n}, nil
}

func (f *comalFile) writeValue(v Value) error {
	var line string
	switch v.Kind {
	case valInt, valFloat:
		line = format(v)
	case valStr:
		line = encodeString(v.Str)
	default:
		return fmt.Errorf("Wert erwartet")
	}
	if _, err := fmt.Fprintln(f.f, line); err != nil {
		return err
	}
	f.lines = append(f.lines, line)
	f.pos = len(f.lines)
	return nil
}

func encodeString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`""`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func decodeString(line string) (string, error) {
	if len(line) < 2 || line[0] != '"' || line[len(line)-1] != '"' {
		return "", fmt.Errorf("Datei beschädigt")
	}
	var b strings.Builder
	r := []rune(line)
	for i := 1; i < len(r)-1; i++ {
		if r[i] == '"' {
			if i+1 >= len(r)-1 || r[i+1] != '"' {
				return "", fmt.Errorf("Datei beschädigt")
			}
			b.WriteByte('"')
			i++
			continue
		}
		if r[i] == '\\' {
			if i+1 >= len(r)-1 {
				return "", fmt.Errorf("Datei beschädigt")
			}
			switch r[i+1] {
			case '\\':
				b.WriteByte('\\')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			default:
				return "", fmt.Errorf("Datei beschädigt")
			}
			i++
			continue
		}
		b.WriteRune(r[i])
	}
	return b.String(), nil
}
