package runtime

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/willie68/gocomal/internal/parser"
	"github.com/willie68/gocomal/internal/tokenizer"
)

func (m *machine) doZone(s *parser.ZoneStmt) error {
	v, err := m.eval(s.Width)
	if err != nil {
		return err
	}
	n, err := wholeExact(v)
	if err != nil {
		return err
	}
	if n < 0 {
		return fmt.Errorf("ZONE: nicht negativ")
	}
	m.env.SetZone(int(n))
	return nil
}

func (m *machine) doPrint(s *parser.PrintStmt) error {
	if s.File != nil {
		return m.doPrintFile(s)
	}
	if s.Using != nil {
		return m.doPrintUsing(s)
	}
	for i, e := range s.Exprs {
		if i < len(s.Tabs) && s.Tabs[i] {
			if err := m.doTab(e); err != nil {
				return err
			}
		} else {
			v, err := m.eval(e)
			if err != nil {
				return err
			}
			m.write(format(v))
		}
		if i < len(s.Seps) && s.Seps[i] != 0 {
			m.separate(s.Seps[i])
		}
	}
	if !s.Trail {
		m.newline()
	}
	return nil
}

func (m *machine) doPrintUsing(s *parser.PrintStmt) error {
	text, err := m.usingText(s)
	if err != nil {
		return err
	}
	m.write(text)
	if !s.Trail {
		m.newline()
	}
	return nil
}

func (m *machine) usingText(s *parser.PrintStmt) (string, error) {
	fv, err := m.eval(s.Using)
	if err != nil {
		return "", err
	}
	if fv.Kind != valStr {
		return "", fmt.Errorf("USING: Zeichenkette erwartet")
	}
	nums := make([]float64, len(s.Exprs))
	for i, e := range s.Exprs {
		if i < len(s.Tabs) && s.Tabs[i] {
			return "", fmt.Errorf("USING: Zahl erwartet")
		}
		v, err := m.eval(e)
		if err != nil {
			return "", err
		}
		f, ok := asFloat(v)
		if !ok {
			return "", fmt.Errorf("USING: Zahl erwartet")
		}
		nums[i] = f
	}
	return renderUsing(fv.Str, nums)
}

func (m *machine) doTab(e parser.Expr) error {
	v, err := m.eval(e)
	if err != nil {
		return err
	}
	n, err := wholeExact(v)
	if err != nil {
		return err
	}
	if n < 1 || n > 255 {
		return fmt.Errorf("TAB: Spalte 1 bis 255")
	}
	if m.col < 1 {
		m.col = 1
	}
	if int(n) <= m.col {
		return nil
	}
	m.write(strings.Repeat(" ", int(n)-m.col))
	return nil
}

func (m *machine) separate(sep tokenizer.Kind) {
	switch sep {
	case tokenizer.Semi:
		m.write(" ")
	case tokenizer.Comma:
		m.padZone()
	}
}

func (m *machine) padZone() {
	width := 0
	if m.env != nil {
		width = m.env.Zone()
	}
	if width <= 0 {
		return
	}
	if m.col < 1 {
		m.col = 1
	}
	next := nextZone(m.col, width)
	if next > m.col {
		m.write(strings.Repeat(" ", next-m.col))
	}
}

func nextZone(col, width int) int {
	offset := col - 1
	zone := offset / width
	start := zone*width + 1
	if start < col {
		return (zone+1)*width + 1
	}
	return start + width
}

func (m *machine) write(s string) {
	if m.col < 1 {
		m.col = 1
	}
	fmt.Fprint(m.out, s)
	m.col += utf8.RuneCountInString(s)
}

func (m *machine) newline() {
	fmt.Fprintln(m.out)
	m.col = 1
}

func wholeExact(v Value) (int64, error) {
	switch v.Kind {
	case valInt:
		return v.Int, nil
	case valFloat:
		if math.Trunc(v.Float) != v.Float || math.IsInf(v.Float, 0) || math.IsNaN(v.Float) {
			return 0, fmt.Errorf("Ganzzahl erwartet")
		}
		if v.Float < math.MinInt64 || v.Float > math.MaxInt64 {
			return 0, fmt.Errorf("Ganzzahl erwartet")
		}
		return int64(v.Float), nil
	default:
		return 0, fmt.Errorf("Zahl erwartet")
	}
}

type usingField struct {
	sign bool
	ints int
	frac int
}

func renderUsing(format string, nums []float64) (string, error) {
	runes := []rune(format)
	var b strings.Builder
	n := 0
	for i := 0; i < len(runes); {
		if fieldStart(runes, i) {
			f, used := scanField(runes[i:])
			if n >= len(nums) {
				return "", fmt.Errorf("USING: zu wenig Werte")
			}
			b.WriteString(formatField(nums[n], f))
			n++
			i += used
			continue
		}
		b.WriteRune(runes[i])
		i++
	}
	if n != len(nums) {
		return "", fmt.Errorf("USING: zu viele Werte")
	}
	return b.String(), nil
}

func fieldStart(r []rune, i int) bool {
	if r[i] == '#' {
		return true
	}
	return r[i] == '-' && i+1 < len(r) && r[i+1] == '#'
}

func scanField(r []rune) (usingField, int) {
	i := 0
	f := usingField{frac: -1}
	if r[0] == '-' {
		f.sign = true
		i++
	}
	for i < len(r) {
		switch r[i] {
		case '#':
			if f.frac < 0 {
				f.ints++
			} else {
				f.frac++
			}
			i++
		case '.':
			if f.frac >= 0 || f.ints == 0 || i+1 >= len(r) || r[i+1] != '#' {
				return f, i
			}
			f.frac = 0
			i++
		default:
			return f, i
		}
	}
	return f, i
}

func formatField(n float64, f usingField) string {
	width := f.ints
	if f.sign {
		width++
	}
	if f.frac >= 0 {
		width += 1 + f.frac
	}
	bad := strings.Repeat("#", width)
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return bad
	}
	neg := n < 0
	if neg {
		n = -n
	}
	fracDigits := 0
	if f.frac >= 0 {
		fracDigits = f.frac
	}
	pow := math.Pow(10, float64(fracDigits))
	n = math.Round(n*pow) / pow
	ip := math.Floor(n + 1e-8)
	is := strconv.FormatFloat(ip, 'f', 0, 64)
	if len(is) > f.ints || (neg && len(is) == f.ints && !f.sign) {
		return bad
	}
	pad := f.ints - len(is)
	if f.sign {
		pad++
	}
	digits := strings.Repeat(" ", pad) + is
	if neg {
		if pad == 0 {
			return bad
		}
		buf := []rune(digits)
		buf[pad-1] = '-'
		digits = string(buf)
	}
	if f.frac < 0 {
		return digits
	}
	fp := n - ip
	fs := strconv.FormatFloat(fp+1, 'f', fracDigits, 64)
	dot := strings.IndexByte(fs, '.')
	return digits + "." + fs[dot+1:]
}
