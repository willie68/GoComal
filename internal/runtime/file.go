package runtime

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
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
	scanner   *bufio.Scanner
	ready     bool // Das aktuelle Scanner-Token wurde von EOF vorgelesen.
	recLen    int
	pending   string // Ungelesener Teil des aktuellen RANDOM-Satzes.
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
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		return &comalFile{f: f, mode: fileRead, scanner: sc}, nil
	case parser.OpenAppend:
		f, err := os.OpenFile(name, os.O_RDWR|os.O_APPEND, 0)
		if err != nil {
			return nil, fileErr(name, err)
		}
		return &comalFile{f: f, mode: fileAppend}, nil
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
		info, err := f.Stat()
		if err != nil {
			f.Close()
			return nil, fileErr(name, err)
		}
		if info.Size()%int64(recLen) != 0 {
			f.Close()
			return nil, fmt.Errorf("Dateilänge passt nicht zur Satzlänge")
		}
		return &comalFile{
			f: f, mode: fileRandom, recLen: recLen,
			readOnly: s.ReadOnly, writeOnly: s.WriteOnly,
		}, nil
	default:
		return nil, fmt.Errorf("READ, WRITE, APPEND oder RANDOM erwartet")
	}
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
	return m.readFile(s.File, s.Rec, s.Vars, false)
}

func (m *machine) doInputFile(s *parser.InputStmt) error {
	return m.readFile(s.File, s.Rec, s.Vars, true)
}

func (m *machine) readFile(file, record parser.Expr, vars []parser.LValue, text bool) error {
	f, rec, err := m.bindFile(file, record, false)
	if err != nil {
		return err
	}
	if err := f.startRead(rec); err != nil {
		return err
	}
	for _, lv := range vars {
		if err := m.transferIn(f, lv, text); err != nil {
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
	// Erst alle Variablen auswerten, damit ein Fehler keine Teilausgabe erzeugt.
	groups := make([][]Value, len(s.Vars))
	for i, lv := range s.Vars {
		vals, err := m.valuesFrom(lv, i+1 < len(s.Vars))
		if err != nil {
			return err
		}
		groups[i] = vals
	}
	out := f.output()
	for _, vals := range groups {
		for _, v := range vals {
			line, err := encodeTyped(v)
			if err != nil {
				return err
			}
			if err := out.line(line); err != nil {
				return err
			}
		}
	}
	return out.finish(rec)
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
	end := int64(1)
	switch f.mode {
	case fileRead:
		ok, err := f.peekLine()
		if err != nil {
			return Value{}, err
		}
		if ok {
			end = 0
		}
	case fileRandom:
		info, err := f.f.Stat()
		if err != nil {
			return Value{}, fileErr(f.f.Name(), err)
		}
		if info.Size() != 0 {
			end = 0
		}
	}
	return Value{Kind: valInt, Int: end}, nil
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
	if f.mode != fileRandom {
		return nil
	}
	f.pending = ""
	off, err := f.recordOff(rec)
	if err != nil {
		return err
	}
	buf := make([]byte, f.recLen)
	if _, err := f.f.ReadAt(buf, off); err != nil {
		if err == io.EOF {
			return fmt.Errorf("Dateiende")
		}
		return fileErr(f.f.Name(), err)
	}
	f.pending = strings.TrimRight(strings.TrimRight(string(buf), "\x00"), "\n")
	return nil
}

func (f *comalFile) store(rec int, lines []string) error {
	out := f.output()
	for _, line := range lines {
		if err := out.line(line); err != nil {
			return err
		}
	}
	return out.finish(rec)
}

// Nur RANDOM sammelt die Ausgabe einer Anweisung in einem festen Satz.
type fileOutput struct {
	file   *comalFile
	record []byte
	pos    int
}

func (f *comalFile) output() fileOutput {
	out := fileOutput{file: f}
	if f.mode == fileRandom {
		out.record = make([]byte, f.recLen)
	}
	return out
}

func (out *fileOutput) line(line string) error {
	if out.record == nil {
		_, err := fmt.Fprintln(out.file.f, line)
		return err
	}
	if len(line) >= len(out.record)-out.pos {
		return fmt.Errorf("Datensatz zu lang")
	}
	out.pos += copy(out.record[out.pos:], line)
	out.record[out.pos] = '\n'
	out.pos++
	return nil
}

func (out *fileOutput) finish(rec int) error {
	if out.record == nil {
		return nil
	}
	off, err := out.file.recordOff(rec)
	if err != nil {
		return err
	}
	// Hinter dem Dateiende bleiben übersprungene Sätze mit Nullen gefüllt.
	if _, err := out.file.f.WriteAt(out.record, off); err != nil {
		return fmt.Errorf("Datei: %w", err)
	}
	return nil
}

func (f *comalFile) recordOff(rec int) (int64, error) {
	off := int64(rec-1) * int64(f.recLen)
	if rec < 1 || off < 0 || off > maxFileBytes || off+int64(f.recLen) > maxFileBytes {
		return 0, fmt.Errorf("Datensatznummer außerhalb")
	}
	return off, nil
}

func (f *comalFile) peekLine() (bool, error) {
	if !f.ready && f.scanner.Err() == nil {
		f.ready = f.scanner.Scan()
	}
	if err := f.scanner.Err(); err != nil {
		return false, fileErr(f.f.Name(), err)
	}
	return f.ready, nil
}

func (f *comalFile) takeLine() (string, error) {
	if f.mode == fileRandom {
		if f.pending == "" {
			return "", fmt.Errorf("Dateiende")
		}
		line, rest, _ := strings.Cut(f.pending, "\n")
		f.pending = rest
		return line, nil
	}
	ok, err := f.peekLine()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("Dateiende")
	}
	f.ready = false
	return f.scanner.Text(), nil
}

func (m *machine) transferIn(f *comalFile, lv parser.LValue, text bool) error {
	name := strings.ToUpper(lv.Name)
	readValue := func() (Value, error) {
		line, err := f.takeLine()
		if err != nil {
			return Value{}, err
		}
		if text {
			return parseField(line, name)
		}
		return decodeTyped(line)
	}
	s, array := m.wholeArray(lv)
	if array && !text {
		limit := arrayLimit(s)
		for i := range s.arr.elems {
			v, err := readValue()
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
	v, err := readValue()
	if err != nil {
		return err
	}
	if array {
		return fillArray(name, s, v)
	}
	return m.assign(lv, v)
}

func (m *machine) valuesFrom(lv parser.LValue, snapshot bool) ([]Value, error) {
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
		// Spätere Indexausdrücke oder NAME-Parameter können das Feld verändern.
		if snapshot {
			return slices.Clone(s.arr.elems), nil
		}
		return s.arr.elems, nil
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
