package runtime

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/willie68/gocomal/internal/parser"
	"github.com/willie68/gocomal/internal/tokenizer"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func (m *machine) evalBuiltin(e *parser.BuiltinExpr) (Value, error) {
	args := make([]Value, len(e.Args))
	for i, a := range e.Args {
		v, err := m.eval(a)
		if err != nil {
			return Value{}, err
		}
		args[i] = v
	}
	switch e.Op {
	case tokenizer.Rnd:
		return builtinRnd(args)
	case tokenizer.Abs:
		return builtinAbs(args[0])
	case tokenizer.Sgn:
		return builtinSgn(args[0])
	case tokenizer.IntKw:
		return builtinInt(args[0])
	case tokenizer.Sqr:
		return builtinSqrt(args[0])
	case tokenizer.Exp:
		return builtinExp(args[0])
	case tokenizer.Log:
		return builtinLog(args[0])
	case tokenizer.Ln:
		return builtinLn(args[0])
	case tokenizer.Acs:
		return builtinArc(math.Acos, "ACS", args[0])
	case tokenizer.Asn:
		return builtinArc(math.Asin, "ASN", args[0])
	case tokenizer.Deg:
		return builtinScale(180/math.Pi, args[0])
	case tokenizer.Rad:
		return builtinScale(math.Pi/180, args[0])
	case tokenizer.Frac:
		return builtinFrac(args[0])
	case tokenizer.Round:
		return builtinRound(args[0])
	case tokenizer.Pi:
		return Value{Kind: valFloat, Float: math.Pi}, nil
	case tokenizer.Err:
		return Value{Kind: valInt, Int: int64(m.errCode)}, nil
	case tokenizer.Spc:
		return builtinSpc(args[0])
	case tokenizer.Sin:
		return builtinTrig(math.Sin, args[0])
	case tokenizer.Cos:
		return builtinTrig(math.Cos, args[0])
	case tokenizer.Tan:
		return builtinTrig(math.Tan, args[0])
	case tokenizer.Atn:
		return builtinTrig(math.Atan, args[0])
	case tokenizer.Len:
		return builtinLen(args[0])
	case tokenizer.Val:
		return builtinVal(args[0])
	case tokenizer.Ord:
		return builtinOrd(args[0])
	case tokenizer.Chr:
		return builtinChr(args[0])
	case tokenizer.StrFunc:
		return builtinStr(args[0])
	case tokenizer.ErrText:
		return Value{Kind: valStr, Str: m.errText}, nil
	case tokenizer.ErrLine:
		return Value{Kind: valInt, Int: int64(m.errLine)}, nil
	case tokenizer.DirStr:
		return m.builtinDir()
	case tokenizer.UnitStr:
		return Value{Kind: valStr, Str: m.env.root().unitName()}, nil
	case tokenizer.EofKw:
		return m.builtinEof(args[0])
	default:
		return Value{}, fmt.Errorf("%s wird noch nicht unterstützt", e.Op.String())
	}
}

func needNum(v Value) (float64, error) {
	f, ok := asFloat(v)
	if !ok {
		return 0, fmt.Errorf("Zahl erwartet")
	}
	return f, nil
}

func needStr(v Value) (string, error) {
	if v.Kind != valStr {
		return "", fmt.Errorf("Zeichenkette erwartet")
	}
	return v.Str, nil
}

func finite(f float64) (Value, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return Value{}, fmt.Errorf("ungültige Zahl")
	}
	return Value{Kind: valFloat, Float: f}, nil
}

func builtinAbs(v Value) (Value, error) {
	switch v.Kind {
	case valInt:
		if v.Int < 0 {
			if v.Int == math.MinInt64 {
				return Value{}, fmt.Errorf("ungültige Zahl")
			}
			return Value{Kind: valInt, Int: -v.Int}, nil
		}
		return v, nil
	case valFloat:
		return Value{Kind: valFloat, Float: math.Abs(v.Float)}, nil
	default:
		return Value{}, fmt.Errorf("Zahl erwartet")
	}
}

func builtinSgn(v Value) (Value, error) {
	f, err := needNum(v)
	if err != nil {
		return Value{}, err
	}
	switch {
	case f > 0:
		return Value{Kind: valInt, Int: 1}, nil
	case f < 0:
		return Value{Kind: valInt, Int: -1}, nil
	default:
		return Value{Kind: valInt, Int: 0}, nil
	}
}

func builtinInt(v Value) (Value, error) {
	switch v.Kind {
	case valInt:
		return v, nil
	case valFloat:
		t := math.Trunc(v.Float)
		if t >= math.MinInt64 && t <= math.MaxInt64 {
			return Value{Kind: valInt, Int: int64(t)}, nil
		}
		return Value{Kind: valFloat, Float: t}, nil
	default:
		return Value{}, fmt.Errorf("Zahl erwartet")
	}
}

func builtinSqrt(v Value) (Value, error) {
	f, err := needNum(v)
	if err != nil {
		return Value{}, err
	}
	if f < 0 {
		return Value{}, fmt.Errorf("SQR: negative Zahl")
	}
	return finite(math.Sqrt(f))
}

func builtinExp(v Value) (Value, error) {
	f, err := needNum(v)
	if err != nil {
		return Value{}, err
	}
	return finite(math.Exp(f))
}

func builtinLn(v Value) (Value, error) {
	f, err := needNum(v)
	if err != nil {
		return Value{}, err
	}
	if f <= 0 {
		return Value{}, fmt.Errorf("LN: positive Zahl erwartet")
	}
	return finite(math.Log(f))
}

func builtinArc(fn func(float64) float64, name string, v Value) (Value, error) {
	f, err := needNum(v)
	if err != nil {
		return Value{}, err
	}
	if f < -1 || f > 1 {
		return Value{}, fmt.Errorf("%s: Argument außerhalb", name)
	}
	return finite(fn(f))
}

func builtinScale(factor float64, v Value) (Value, error) {
	f, err := needNum(v)
	if err != nil {
		return Value{}, err
	}
	return finite(f * factor)
}

func builtinFrac(v Value) (Value, error) {
	switch v.Kind {
	case valInt:
		return Value{Kind: valInt, Int: 0}, nil
	case valFloat:
		return finite(v.Float - math.Trunc(v.Float))
	default:
		return Value{}, fmt.Errorf("Zahl erwartet")
	}
}

func builtinRound(v Value) (Value, error) {
	switch v.Kind {
	case valInt:
		return v, nil
	case valFloat:
		r := math.Round(v.Float)
		if r >= math.MinInt64 && r <= math.MaxInt64 && !math.IsInf(r, 0) {
			return Value{Kind: valInt, Int: int64(r)}, nil
		}
		return finite(r)
	default:
		return Value{}, fmt.Errorf("Zahl erwartet")
	}
}

func builtinSpc(v Value) (Value, error) {
	n, err := wholeExact(v)
	if err != nil {
		return Value{}, err
	}
	if n < 0 || n > 32767 {
		return Value{}, fmt.Errorf("SPC$: 0 bis 32767 erwartet")
	}
	return Value{Kind: valStr, Str: strings.Repeat(" ", int(n))}, nil
}

func builtinLog(v Value) (Value, error) {
	f, err := needNum(v)
	if err != nil {
		return Value{}, err
	}
	if f <= 0 {
		return Value{}, fmt.Errorf("LOG: positive Zahl erwartet")
	}
	return finite(math.Log10(f))
}

func builtinTrig(fn func(float64) float64, v Value) (Value, error) {
	f, err := needNum(v)
	if err != nil {
		return Value{}, err
	}
	return finite(fn(f))
}

func builtinLen(v Value) (Value, error) {
	s, err := needStr(v)
	if err != nil {
		return Value{}, err
	}
	return Value{Kind: valInt, Int: int64(len([]rune(s)))}, nil
}

func builtinVal(v Value) (Value, error) {
	s, err := needStr(v)
	if err != nil {
		return Value{}, err
	}
	return parseNumber(strings.TrimSpace(s))
}

func parseNumber(text string) (Value, error) {
	if text == "" {
		return Value{}, fmt.Errorf("VAL: Zahl erwartet")
	}
	if strings.ContainsAny(text, ".eE") {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return Value{}, fmt.Errorf("VAL: Zahl erwartet")
		}
		return Value{Kind: valFloat, Float: f}, nil
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return Value{}, fmt.Errorf("VAL: Zahl erwartet")
	}
	return Value{Kind: valInt, Int: n}, nil
}

func builtinOrd(v Value) (Value, error) {
	s, err := needStr(v)
	if err != nil {
		return Value{}, err
	}
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 || (r == utf8.RuneError && size == 1) {
		return Value{}, fmt.Errorf("ORD: Zeichen erwartet")
	}
	return Value{Kind: valInt, Int: int64(r)}, nil
}

func builtinChr(v Value) (Value, error) {
	f, err := needNum(v)
	if err != nil {
		return Value{}, err
	}
	n := math.Trunc(f)
	if n < 0 || n > 255 {
		return Value{}, fmt.Errorf("CHR$: Code 0 bis 255 erwartet")
	}
	return Value{Kind: valStr, Str: string(byte(n))}, nil
}

func builtinStr(v Value) (Value, error) {
	if v.Kind == valStr {
		return Value{}, fmt.Errorf("Zahl erwartet")
	}
	return Value{Kind: valStr, Str: format(v)}, nil
}

func builtinRnd(args []Value) (Value, error) {
	switch len(args) {
	case 0:
		return Value{Kind: valFloat, Float: rand.Float64()}, nil
	case 1:
		n, err := whole(args[0])
		if err != nil {
			return Value{}, err
		}
		v, err := rndRange(0, n)
		if err != nil {
			return Value{}, err
		}
		return Value{Kind: valInt, Int: v}, nil
	case 2:
		a, err := whole(args[0])
		if err != nil {
			return Value{}, err
		}
		b, err := whole(args[1])
		if err != nil {
			return Value{}, err
		}
		v, err := rndRange(a, b)
		if err != nil {
			return Value{}, err
		}
		return Value{Kind: valInt, Int: v}, nil
	default:
		return Value{}, fmt.Errorf("RND: zu viele Argumente")
	}
}

func whole(v Value) (int64, error) {
	switch v.Kind {
	case valInt:
		return v.Int, nil
	case valFloat:
		t := math.Trunc(v.Float)
		if t < math.MinInt64 || t > math.MaxInt64 {
			return 0, fmt.Errorf("Ganzzahl erwartet")
		}
		return int64(t), nil
	default:
		return 0, fmt.Errorf("Zahl erwartet")
	}
}

func rndRange(a, b int64) (int64, error) {
	if a > b {
		a, b = b, a
	}
	diff := int64(uint64(b) - uint64(a))
	if diff == math.MaxInt64 {
		return 0, fmt.Errorf("RND: Bereich zu groß")
	}
	if diff == 0 {
		return a, nil
	}
	return a + rand.Int63n(diff+1), nil
}
