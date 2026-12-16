package runtime

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/willie68/gocomal/internal/parser"
)

const (
	maxRecLen    = 65535
	maxFileBytes = 8 << 20
)

type fileMode int

const (
	fileRead fileMode = iota
	fileWrite
	fileAppend
	fileRandom
)

// comalFile ist eine geöffnete Datei.
// Sequentielle Dateien speichern jeden Wert in einer eigenen Zeile.
// RANDOM-Dateien bestehen aus Sätzen fester Länge; der Inhalt ist dieselbe
// Zeilenform, mit Nullbytes auf die Satzlänge aufgefüllt.
type comalFile struct {
	f         *os.File
	mode      fileMode
	readOnly  bool
	writeOnly bool
	lines     []string
	pos       int
	recLen    int
	data      []byte
	pending   []string
	pendPos   int
	usePend   bool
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
	root.closeSelect()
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
	recLen := 0
	if s.Mode == parser.OpenRandom {
		recLen, err = m.recordLength(s.RecLen)
		if err != nil {
			return err
		}
	}
	root := m.env.root()
	if root.files == nil {
		root.files = map[int]*comalFile{}
	}
	if _, ok := root.files[n]; ok {
		return fmt.Errorf("Datei %d ist schon offen", n)
	}
	cf, err := openComal(name.Str, s, recLen)
	if err != nil {
		return err
	}
	root.files[n] = cf
	return nil
}

func openComal(name string, s *parser.OpenStmt, recLen int) (*comalFile, error) {
	switch s.Mode {
	case parser.OpenWrite:
		f, err := os.Create(name)
		if err != nil {
			return nil, fileErr(name, err)
		}
		return &comalFile{f: f, mode: fileWrite}, nil
	case parser.OpenRead:
		f, err := os.Open(name)
		if err != nil {
			return nil, fileErr(name, err)
		}
		return loadSequential(f, name, fileRead)
	case parser.OpenAppend:
		f, err := os.OpenFile(name, os.O_RDWR, 0)
		if err != nil {
			return nil, fileErr(name, err)
		}
		cf, err := loadSequential(f, name, fileAppend)
		if err != nil {
			return nil, err
		}
		if _, err := cf.f.Seek(0, io.SeekEnd); err != nil {
			cf.f.Close()
			return nil, fileErr(name, err)
		}
		cf.pos = len(cf.lines)
		return cf, nil
	case parser.OpenRandom:
		flag := os.O_RDWR
		if s.ReadOnly {
			flag = os.O_RDONLY
		} else {
			flag |= os.O_CREATE
		}
		f, err := os.OpenFile(name, flag, 0o644)
		if err != nil {
			return nil, fileErr(name, err)
		}
		data, err := io.ReadAll(f)
		if err != nil {
			f.Close()
			return nil, fileErr(name, err)
		}
		if len(data)%recLen != 0 {
			f.Close()
			return nil, fmt.Errorf("Dateilänge passt nicht zur Satzlänge")
		}
		return &comalFile{
			f: f, mode: fileRandom, recLen: recLen, data: data,
			readOnly: s.ReadOnly, writeOnly: s.WriteOnly,
		}, nil
	default:
		return nil, fmt.Errorf("READ, WRITE, APPEND oder RANDOM erwartet")
	}
}

func loadSequential(f *os.File, name string, mode fileMode) (*comalFile, error) {
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		f.Close()
		return nil, fileErr(name, err)
	}
	return &comalFile{f: f, mode: mode, lines: lines}, nil
}

func fileErr(name string, err error) error {
	if os.IsNotExist(err) {
		return fmt.Errorf("Datei %s: nicht gefunden", name)
	}
	return fmt.Errorf("Datei %s: %w", name, err)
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
	f, rec, err := m.bindFile(s.File, s.Rec, false)
	if err != nil {
		return err
	}
	if err := f.startRead(rec); err != nil {
		return err
	}
	for _, lv := range s.Vars {
		if err := m.transferIn(f, lv, false); err != nil {
			return err
		}
	}
	return nil
}

func (m *machine) doWriteFile(s *parser.WriteStmt) error {
	f, rec, err := m.bindFile(s.File, s.Rec, true)
	if err != nil {
		return err
	}
	var lines []string
	for _, lv := range s.Vars {
		vals, err := m.valuesFrom(lv)
		if err != nil {
			return err
		}
		for _, v := range vals {
			line, err := encodeTyped(v)
			if err != nil {
				return err
			}
			lines = append(lines, line)
		}
	}
	return f.store(rec, lines)
}

func (m *machine) doPrintFile(s *parser.PrintStmt) error {
	f, rec, err := m.bindFile(s.File, s.Rec, true)
	if err != nil {
		return err
	}
	lines, err := m.printLines(s)
	if err != nil {
		return err
	}
	return f.store(rec, lines)
}

func (m *machine) doInputFile(s *parser.InputStmt) error {
	f, rec, err := m.bindFile(s.File, s.Rec, false)
	if err != nil {
		return err
	}
	if err := f.startRead(rec); err != nil {
		return err
	}
	for _, lv := range s.Vars {
		if err := m.transferIn(f, lv, true); err != nil {
			return err
		}
	}
	return nil
}

func (m *machine) printLines(s *parser.PrintStmt) ([]string, error) {
	if s.Using != nil {
		text, err := m.usingText(s)
		if err != nil {
			return nil, err
		}
		if strings.Contains(text, "\n") {
			return nil, fmt.Errorf("Zeilenumbruch in der Ausgabe")
		}
		return []string{text}, nil
	}
	if len(s.Exprs) == 0 {
		return []string{""}, nil
	}
	lines := make([]string, 0, len(s.Exprs))
	for i, e := range s.Exprs {
		if i < len(s.Tabs) && s.Tabs[i] {
			return nil, fmt.Errorf("TAB gilt nicht in einer Datei")
		}
		v, err := m.eval(e)
		if err != nil {
			return nil, err
		}
		line := format(v)
		if strings.Contains(line, "\n") {
			return nil, fmt.Errorf("Zeilenumbruch in der Ausgabe")
		}
		lines = append(lines, line)
	}
	return lines, nil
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
	if f.mode == fileRandom {
		if len(f.data) == 0 {
			end = 1
		}
	} else if f.pos >= len(f.lines) {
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

func (m *machine) recordLength(e parser.Expr) (int, error) {
	v, err := m.eval(e)
	if err != nil {
		return 0, err
	}
	n, err := wholeExact(v)
	if err != nil || n < 1 || n > maxRecLen {
		return 0, fmt.Errorf("Satzlänge außerhalb")
	}
	return int(n), nil
}

func (m *machine) recordNumber(e parser.Expr) (int, error) {
	v, err := m.eval(e)
	if err != nil {
		return 0, err
	}
	n, err := wholeExact(v)
	if err != nil || n < 1 || n > 1_000_000 {
		return 0, fmt.Errorf("Datensatznummer außerhalb")
	}
	return int(n), nil
}

func (m *machine) bindFile(numExpr, recExpr parser.Expr, writing bool) (*comalFile, int, error) {
	n, err := m.fileNumber(numExpr)
	if err != nil {
		return nil, 0, err
	}
	f := m.env.root().files[n]
	if f == nil {
		return nil, 0, fmt.Errorf("Datei %d ist nicht offen", n)
	}
	if err := f.allow(writing); err != nil {
		return nil, 0, fmt.Errorf("Datei %d %s", n, err.Error())
	}
	if f.mode == fileRandom {
		if recExpr == nil {
			return nil, 0, fmt.Errorf("Datensatznummer erwartet")
		}
		rec, err := m.recordNumber(recExpr)
		if err != nil {
			return nil, 0, err
		}
		return f, rec, nil
	}
	if recExpr != nil {
		return nil, 0, fmt.Errorf("Datensatznummer nur bei RANDOM")
	}
	return f, 0, nil
}

func (f *comalFile) allow(writing bool) error {
	switch f.mode {
	case fileRead:
		if writing {
			return fmt.Errorf("ist nur zum Lesen offen")
		}
	case fileWrite, fileAppend:
		if !writing {
			return fmt.Errorf("ist nur zum Schreiben offen")
		}
	case fileRandom:
		if writing && f.readOnly {
			return fmt.Errorf("ist nur zum Lesen offen")
		}
		if !writing && f.writeOnly {
			return fmt.Errorf("ist nur zum Schreiben offen")
		}
	}
	return nil
}

func (f *comalFile) startRead(rec int) error {
	f.usePend = false
	f.pending = nil
	f.pendPos = 0
	if f.mode != fileRandom {
		return nil
	}
	off, err := f.recordOff(rec)
	if err != nil {
		return err
	}
	end := off + f.recLen
	if end > len(f.data) {
		return fmt.Errorf("Dateiende")
	}
	f.pending = unpackRecord(f.data[off:end])
	f.usePend = true
	return nil
}

func (f *comalFile) store(rec int, lines []string) error {
	if f.mode == fileRandom {
		return f.writeRecord(rec, lines)
	}
	for _, line := range lines {
		if err := f.appendRaw(line); err != nil {
			return err
		}
	}
	return nil
}

func (f *comalFile) appendRaw(line string) error {
	if _, err := fmt.Fprintln(f.f, line); err != nil {
		return err
	}
	f.lines = append(f.lines, line)
	f.pos = len(f.lines)
	return nil
}

func (f *comalFile) writeRecord(rec int, lines []string) error {
	packed, err := packRecord(lines, f.recLen)
	if err != nil {
		return err
	}
	off, err := f.recordOff(rec)
	if err != nil {
		return err
	}
	end := off + f.recLen
	if end > len(f.data) {
		extra := make([]byte, end-len(f.data))
		if _, err := f.f.WriteAt(extra, int64(len(f.data))); err != nil {
			return fmt.Errorf("Datei: %w", err)
		}
		f.data = append(f.data, extra...)
	}
	copy(f.data[off:end], packed)
	if _, err := f.f.WriteAt(packed, int64(off)); err != nil {
		return fmt.Errorf("Datei: %w", err)
	}
	return nil
}

func (f *comalFile) recordOff(rec int) (int, error) {
	off := int64(rec-1) * int64(f.recLen)
	if rec < 1 || off < 0 || off > maxFileBytes || off+int64(f.recLen) > maxFileBytes {
		return 0, fmt.Errorf("Datensatznummer außerhalb")
	}
	return int(off), nil
}

func (f *comalFile) takeLine() (string, error) {
	if f.usePend {
		if f.pendPos >= len(f.pending) {
			return "", fmt.Errorf("Dateiende")
		}
		s := f.pending[f.pendPos]
		f.pendPos++
		return s, nil
	}
	if f.pos >= len(f.lines) {
		return "", fmt.Errorf("Dateiende")
	}
	line := f.lines[f.pos]
	f.pos++
	return line, nil
}

func (m *machine) transferIn(f *comalFile, lv parser.LValue, text bool) error {
	name := strings.ToUpper(lv.Name)
	parse := func(line string) (Value, error) {
		if text {
			return parseField(line, name)
		}
		return decodeTyped(line)
	}
	if len(lv.Index) == 0 && lv.Sub == nil {
		if s, ok := m.env.find(name); ok && s.arr != nil {
			limit := arrayLimit(s)
			if text {
				line, err := f.takeLine()
				if err != nil {
					return err
				}
				v, err := parse(line)
				if err != nil {
					return err
				}
				return fillArray(name, s, v)
			}
			for i := range s.arr.elems {
				line, err := f.takeLine()
				if err != nil {
					return err
				}
				v, err := parse(line)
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
	line, err := f.takeLine()
	if err != nil {
		return err
	}
	v, err := parse(line)
	if err != nil {
		return err
	}
	return m.assign(lv, v)
}

func (m *machine) valuesFrom(lv parser.LValue) ([]Value, error) {
	name := strings.ToUpper(lv.Name)
	if lv.Sub != nil {
		var ix []int
		var err error
		if len(lv.Index) > 0 {
			ix, err = m.intArgs(lv.Index)
			if err != nil {
				return nil, err
			}
		}
		v, err := m.substr(name, ix, lv.Sub.Start, lv.Sub.End)
		if err != nil {
			return nil, err
		}
		return []Value{v}, nil
	}
	if len(lv.Index) > 0 {
		ix, err := m.intArgs(lv.Index)
		if err != nil {
			return nil, err
		}
		v, err := m.env.getIndex(name, ix)
		if err != nil {
			return nil, err
		}
		return []Value{v}, nil
	}
	s, ok := m.env.find(name)
	if !ok {
		return nil, fmt.Errorf("Variable %s ist nicht definiert", name)
	}
	if s.nameExpr != nil {
		v, err := m.evalName(s)
		if err != nil {
			return nil, err
		}
		return []Value{v}, nil
	}
	if s.arr != nil {
		out := make([]Value, len(s.arr.elems))
		copy(out, s.arr.elems)
		return out, nil
	}
	return []Value{s.val}, nil
}

func encodeTyped(v Value) (string, error) {
	switch v.Kind {
	case valInt, valFloat:
		return format(v), nil
	case valStr:
		return encodeString(v.Str), nil
	default:
		return "", fmt.Errorf("Wert erwartet")
	}
}

func decodeTyped(line string) (Value, error) {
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

func packRecord(lines []string, recLen int) ([]byte, error) {
	var b strings.Builder
	for _, ln := range lines {
		b.WriteString(ln)
		b.WriteByte('\n')
	}
	if b.Len() > recLen {
		return nil, fmt.Errorf("Datensatz zu lang")
	}
	rec := make([]byte, recLen)
	copy(rec, b.String())
	return rec, nil
}

func unpackRecord(rec []byte) []string {
	s := strings.TrimRight(string(rec), "\x00")
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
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
