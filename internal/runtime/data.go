package runtime

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"github.com/willie68/gocomal/internal/parser"
)

func (m *machine) assign(lv parser.LValue, v Value) error {
	if lv.Sub != nil {
		return m.assignSubstr(lv, v)
	}
	if len(lv.Index) > 0 {
		ix, err := m.intArgs(lv.Index)
		if err != nil {
			return err
		}
		return m.env.setIndex(lv.Name, ix, v)
	}
	return m.env.Set(lv.Name, v)
}

func (m *machine) doDim(s *parser.DimStmt) error {
	for _, item := range s.Items {
		name := strings.ToUpper(item.Name)
		if m.env.param[name] {
			return fmt.Errorf("%s ist ein Parameter", name)
		}
		dest, shared := m.dimPlace(name)
		if item.StrLen != nil && !strings.HasSuffix(name, "$") {
			return fmt.Errorf("%s: OF nur bei Zeichenketten", name)
		}
		limit := maxStr
		if item.StrLen != nil {
			n, err := m.evalInt(item.StrLen)
			if err != nil {
				return err
			}
			if n < 0 {
				return fmt.Errorf("%s: Länge außerhalb", name)
			}
			limit = n
		}
		if len(item.Bounds) == 0 {
			if !strings.HasSuffix(name, "$") {
				return fmt.Errorf("%s: Zeichenkette erwartet", name)
			}
			slot := &slot{val: Value{Kind: valStr, Str: ""}, maxStr: limit}
			if shared != nil {
				*shared = *slot
			} else {
				dest.vars[name] = slot
			}
			continue
		}
		dims := make([]bound, len(item.Bounds))
		total := 1
		for i, b := range item.Bounds {
			high, err := m.evalInt(b.High)
			if err != nil {
				return err
			}
			low := 1
			if b.Low != nil {
				low, err = m.evalInt(b.Low)
				if err != nil {
					return err
				}
			}
			if high < low {
				return fmt.Errorf("%s: Bereich leer", name)
			}
			size := high - low + 1
			if size <= 0 || total > 100000/size {
				return fmt.Errorf("%s: Feld zu groß", name)
			}
			total *= size
			dims[i] = bound{low: low, high: high}
		}
		elems := make([]Value, total)
		blank := zeroVal(name)
		for i := range elems {
			elems[i] = blank
		}
		slot := &slot{maxStr: limit, arr: &arrayVal{dims: dims, elems: elems}}
		if shared != nil {
			*shared = *slot
		} else {
			dest.vars[name] = slot
		}
	}
	return nil
}

func (m *machine) dimPlace(name string) (*Env, *slot) {
	if m.env.local[name] {
		return m.env, m.env.vars[name]
	}
	dest := m.env
	if !dest.closed {
		dest = dest.home()
	}
	if s, ok := dest.vars[name]; ok {
		return dest, s
	}
	return dest, nil
}

func zeroVal(name string) Value {
	switch {
	case strings.HasSuffix(name, "#"):
		return Value{Kind: valInt}
	case strings.HasSuffix(name, "$"):
		return Value{Kind: valStr}
	default:
		return Value{Kind: valFloat}
	}
}

func (m *machine) doInput(s *parser.InputStmt) error {
	if s.File != nil {
		return m.doInputFile(s)
	}
	if s.Prompt != nil {
		v, err := m.eval(s.Prompt)
		if err != nil {
			return err
		}
		fmt.Fprint(m.out, format(v))
	}
	line, err := m.readLine()
	if err != nil {
		return err
	}
	parts := splitFields(line)
	if len(parts) < len(s.Vars) {
		return fmt.Errorf("zu wenige Eingaben")
	}
	for i, lv := range s.Vars {
		val, err := parseField(parts[i], lv.Name)
		if err != nil {
			return err
		}
		if err := m.assign(lv, val); err != nil {
			return err
		}
	}
	return nil
}

func (m *machine) doRead(s *parser.ReadStmt) error {
	for _, lv := range s.Vars {
		if m.dataPos >= len(m.data) {
			return fmt.Errorf("keine weiteren Daten")
		}
		v, err := m.eval(m.data[m.dataPos])
		m.dataPos++
		if err != nil {
			return err
		}
		if err := m.assign(lv, v); err != nil {
			return err
		}
	}
	return nil
}

func (m *machine) readLine() (string, error) {
	if m.in == nil {
		return "", fmt.Errorf("keine Eingabe")
	}
	if m.reader == nil {
		if br, ok := m.in.(*bufio.Reader); ok {
			m.reader = br
		} else {
			m.reader = bufio.NewReader(m.in)
		}
	}
	line, err := m.reader.ReadString('\n')
	line = strings.TrimRight(line, "\r\n")
	if err != nil && line == "" {
		return "", fmt.Errorf("Eingabeende")
	}
	return line, nil
}

func splitFields(s string) []string {
	var out []string
	var b strings.Builder
	inQuote := false
	for _, r := range s {
		switch {
		case r == '"':
			inQuote = !inQuote
			b.WriteRune(r)
		case r == ',' && !inQuote:
			out = append(out, strings.TrimSpace(b.String()))
			b.Reset()
		default:
			b.WriteRune(r)
		}
	}
	out = append(out, strings.TrimSpace(b.String()))
	return out
}

func parseField(text, name string) (Value, error) {
	name = strings.ToUpper(name)
	if strings.HasSuffix(name, "$") {
		if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
			text = text[1 : len(text)-1]
		}
		return Value{Kind: valStr, Str: text}, nil
	}
	if strings.ContainsAny(text, ".eE") {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return Value{}, fmt.Errorf("ungültige Eingabe")
		}
		return Value{Kind: valFloat, Float: f}, nil
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return Value{}, fmt.Errorf("ungültige Eingabe")
	}
	return Value{Kind: valInt, Int: n}, nil
}

func (m *machine) intArgs(args []parser.Expr) ([]int, error) {
	out := make([]int, len(args))
	for i, a := range args {
		n, err := m.evalInt(a)
		if err != nil {
			return nil, err
		}
		out[i] = n
	}
	return out, nil
}

func (m *machine) evalInt(e parser.Expr) (int, error) {
	v, err := m.eval(e)
	if err != nil {
		return 0, err
	}
	if v.Kind != valInt {
		return 0, fmt.Errorf("Ganzzahl erwartet")
	}
	return int(v.Int), nil
}

func (m *machine) substr(name string, ix []int, startE, endE parser.Expr) (Value, error) {
	cur, _, err := m.loadString(name, ix)
	if err != nil {
		return Value{}, err
	}
	start, end, err := m.substrBounds(startE, endE, len([]rune(cur)))
	if err != nil {
		return Value{}, err
	}
	if start < 1 || end > len([]rune(cur)) || start > end {
		return Value{}, fmt.Errorf("Teilzeichenkette außerhalb")
	}
	return Value{Kind: valStr, Str: string([]rune(cur)[start-1 : end])}, nil
}

func (m *machine) assignSubstr(lv parser.LValue, v Value) error {
	if v.Kind != valStr {
		return fmt.Errorf("%s: Zeichenkette erwartet", lv.Name)
	}
	var ix []int
	var err error
	if len(lv.Index) > 0 {
		ix, err = m.intArgs(lv.Index)
		if err != nil {
			return err
		}
	}
	cur, limit, err := m.loadString(lv.Name, ix)
	if err != nil {
		return err
	}
	start, end, err := m.substrBounds(lv.Sub.Start, lv.Sub.End, len([]rune(cur)))
	if err != nil {
		return err
	}
	next, err := splice(cur, start, end, v.Str, limit)
	if err != nil {
		return err
	}
	if ix == nil {
		return m.env.Set(lv.Name, Value{Kind: valStr, Str: next})
	}
	return m.env.setIndex(lv.Name, ix, Value{Kind: valStr, Str: next})
}

func (m *machine) loadString(name string, ix []int) (string, int, error) {
	name = strings.ToUpper(name)
	s, ok := m.env.find(name)
	if !ok {
		return "", 0, fmt.Errorf("Variable %s ist nicht definiert", name)
	}
	limit := s.maxStr
	if limit <= 0 {
		limit = maxStr
	}
	if ix == nil {
		if s.arr != nil {
			return "", 0, fmt.Errorf("%s: Index fehlt", name)
		}
		if s.val.Kind != valStr {
			return "", 0, fmt.Errorf("%s: Zeichenkette erwartet", name)
		}
		return s.val.Str, limit, nil
	}
	v, err := m.env.getIndex(name, ix)
	if err != nil {
		return "", 0, err
	}
	if v.Kind != valStr {
		return "", 0, fmt.Errorf("%s: Zeichenkette erwartet", name)
	}
	return v.Str, limit, nil
}

func (m *machine) substrBounds(startE, endE parser.Expr, length int) (int, int, error) {
	start := 1
	end := length
	if startE != nil {
		n, err := m.evalInt(startE)
		if err != nil {
			return 0, 0, err
		}
		start = n
	}
	if endE != nil {
		n, err := m.evalInt(endE)
		if err != nil {
			return 0, 0, err
		}
		end = n
	}
	return start, end, nil
}

func splice(cur string, start, end int, repl string, limit int) (string, error) {
	if start < 1 || start > end || end > limit {
		return "", fmt.Errorf("Teilzeichenkette außerhalb")
	}
	r := []rune(cur)
	for len(r) < end {
		r = append(r, ' ')
	}
	width := end - start + 1
	rep := []rune(repl)
	if len(rep) < width {
		padded := make([]rune, width)
		copy(padded, rep)
		for i := len(rep); i < width; i++ {
			padded[i] = ' '
		}
		rep = padded
	} else {
		rep = rep[:width]
	}
	copy(r[start-1:end], rep)
	if len(r) > limit {
		r = r[:limit]
	}
	return string(r), nil
}

func (a *arrayVal) offset(ix []int) (int, error) {
	if len(ix) != len(a.dims) {
		return 0, fmt.Errorf("falsche Anzahl Indizes")
	}
	off := 0
	for i, d := range a.dims {
		if ix[i] < d.low || ix[i] > d.high {
			return 0, fmt.Errorf("Index außerhalb")
		}
		off = off*(d.high-d.low+1) + (ix[i] - d.low)
	}
	return off, nil
}

func (e *Env) getIndex(name string, ix []int) (Value, error) {
	name = strings.ToUpper(name)
	s, ok := e.find(name)
	if !ok {
		return Value{}, fmt.Errorf("Variable %s ist nicht definiert", name)
	}
	if s.arr == nil {
		return Value{}, fmt.Errorf("%s ist kein Feld", name)
	}
	off, err := s.arr.offset(ix)
	if err != nil {
		return Value{}, err
	}
	return s.arr.elems[off], nil
}

func (e *Env) setIndex(name string, ix []int, v Value) error {
	name = strings.ToUpper(name)
	s, ok := e.find(name)
	if !ok {
		return fmt.Errorf("Variable %s ist nicht definiert", name)
	}
	if s.arr == nil {
		return fmt.Errorf("%s ist kein Feld", name)
	}
	off, err := s.arr.offset(ix)
	if err != nil {
		return err
	}
	limit := s.maxStr
	if limit <= 0 {
		limit = maxStr
	}
	val, err := coerceLimit(name, v, limit)
	if err != nil {
		return err
	}
	s.arr.elems[off] = val
	return nil
}
