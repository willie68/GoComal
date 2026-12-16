// Package listing formatiert ein Programm so, wie COMAL es bei LIST zeigt.
package listing

import (
	"fmt"
	"strings"

	"github.com/willie68/gocomal/internal/parser"
	"github.com/willie68/gocomal/internal/program"
	"github.com/willie68/gocomal/internal/tokenizer"
)

type block int

const (
	blockIf block = iota
	blockFor
	blockWhile
	blockRepeat
	blockLoop
	blockProc
	blockCase
	blockTrap
)

// Format liefert das Programm mit vierstelligen Zeilennummern, großen Schlüsselwörtern und Einrückung.
func Format(lines []program.Line) string {
	return formatLines(lines, 1, 9999)
}

// FormatRange formatiert das ganze Programm und liefert nur die Zeilen von from bis to.
// Die Einrückung bleibt die des vollständigen Programms.
func FormatRange(lines []program.Line, from, to int) string {
	return formatLines(lines, from, to)
}

// ProcSpan liefert die Zeilen von der PROC oder FUNC name bis zu ihrem ENDPROC oder ENDFUNC.
// Verschachtelte Routinen gehören dazu. Die Einrückung bleibt die des ganzen Programms.
func ProcSpan(lines []program.Line, name string) (from, to int, err error) {
	var stack []bool
	for _, ln := range lines {
		_, stmt := renderBody(ln.Source)
		switch s := stmt.(type) {
		case *parser.ProcStmt:
			if len(stack) == 0 {
				if s.Name != name {
					continue
				}
				from = ln.Number
			}
			stack = append(stack, s.IsFunc)
		case *parser.EndProcStmt:
			if len(stack) == 0 {
				continue
			}
			isFunc := stack[len(stack)-1]
			if isFunc != s.IsFunc {
				closer := "ENDPROC"
				if s.IsFunc {
					closer = "ENDFUNC"
				}
				return 0, 0, fmt.Errorf("Zeile %d: %s passt nicht zu %s", ln.Number, closer, name)
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return from, ln.Number, nil
			}
		}
	}
	if from == 0 {
		return 0, 0, fmt.Errorf("%s ist keine PROC oder FUNC", name)
	}
	closer := "ENDPROC"
	kind := "PROC"
	if stack[0] {
		closer = "ENDFUNC"
		kind = "FUNC"
	}
	return 0, 0, fmt.Errorf("%s %s ohne %s", kind, name, closer)
}

func formatLines(lines []program.Line, from, to int) string {
	var stack []block
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		body, stmt := renderBody(ln.Source)
		level := len(stack)
		switch stmt.(type) {
		case *parser.ElseStmt, *parser.ElifStmt:
			if level > 0 && stack[level-1] == blockIf {
				level--
			}
		case *parser.EndIfStmt:
			level, stack = outdent(stack, blockIf, level)
		case *parser.WhenStmt, *parser.OtherwiseStmt:
			if level > 0 && stack[level-1] == blockCase {
				level--
			}
		case *parser.EndCaseStmt:
			level, stack = outdent(stack, blockCase, level)
		case *parser.HandlerStmt:
			if level > 0 && stack[level-1] == blockTrap {
				level--
			}
		case *parser.EndTrapStmt:
			level, stack = outdent(stack, blockTrap, level)
		case *parser.EndForStmt:
			level, stack = outdent(stack, blockFor, level)
		case *parser.EndWhileStmt:
			level, stack = outdent(stack, blockWhile, level)
		case *parser.UntilStmt:
			level, stack = outdent(stack, blockRepeat, level)
		case *parser.EndLoopStmt:
			level, stack = outdent(stack, blockLoop, level)
		case *parser.EndProcStmt:
			level, stack = outdent(stack, blockProc, level)
		}
		if ln.Number >= from && ln.Number <= to {
			indent := strings.Repeat("  ", level)
			switch {
			case body == "":
				out = append(out, fmt.Sprintf("%04d", ln.Number))
			case indent == "":
				out = append(out, fmt.Sprintf("%04d %s", ln.Number, body))
			default:
				out = append(out, fmt.Sprintf("%04d %s%s", ln.Number, indent, body))
			}
		}
		switch s := stmt.(type) {
		case *parser.IfStmt:
			if s.Body == nil {
				stack = append(stack, blockIf)
			}
		case *parser.CaseStmt:
			stack = append(stack, blockCase)
		case *parser.TrapStmt:
			stack = append(stack, blockTrap)
		case *parser.ForStmt:
			if s.Body == nil {
				stack = append(stack, blockFor)
			}
		case *parser.WhileStmt:
			if s.Body == nil {
				stack = append(stack, blockWhile)
			}
		case *parser.RepeatStmt:
			stack = append(stack, blockRepeat)
		case *parser.LoopStmt:
			stack = append(stack, blockLoop)
		case *parser.ProcStmt:
			stack = append(stack, blockProc)
		}
	}
	return strings.Join(out, "\n")
}

func outdent(stack []block, kind block, level int) (int, []block) {
	if len(stack) == 0 {
		return level, stack
	}
	if stack[len(stack)-1] == kind && level > 0 {
		level--
	}
	return level, stack[:len(stack)-1]
}

func renderBody(source string) (string, parser.Stmt) {
	comment := trailingComment(source)
	tokens, err := tokenizer.Tokenize(source)
	if err != nil {
		return strings.TrimSpace(source), nil
	}
	if len(tokens) > 0 {
		if _, ok, _ := tokenizer.IsLineNumber(tokens[0]); ok {
			tokens = tokens[1:]
		}
	}
	stmt, err := parser.Parse(tokens)
	if err != nil {
		text := strings.TrimSpace(stripNumber(source))
		return text, nil
	}
	body := joinTokens(source, tokens)
	if comment != "" {
		if body == "" {
			body = comment
		} else {
			body += " " + comment
		}
	}
	return body, stmt
}

func stripNumber(source string) string {
	tokens, err := tokenizer.Tokenize(source)
	if err != nil || len(tokens) == 0 {
		return source
	}
	if _, ok, _ := tokenizer.IsLineNumber(tokens[0]); !ok {
		return source
	}
	end := tokens[0].Column - 1 + len(tokens[0].Text)
	if end > len(source) {
		return ""
	}
	return source[end:]
}

func joinTokens(source string, tokens []tokenizer.Token) string {
	var b strings.Builder
	for i, tok := range tokens {
		if i > 0 && spaced(tokens[i-1].Kind, tok.Kind) {
			b.WriteByte(' ')
		}
		b.WriteString(renderToken(source, tok))
	}
	return b.String()
}

func renderToken(source string, tok tokenizer.Token) string {
	switch tok.Kind {
	case tokenizer.Str:
		return `"` + strings.ReplaceAll(tok.Text, `"`, `""`) + `"`
	case tokenizer.Ident:
		start := tok.Column - 1
		end := start + len(tok.Text)
		if start >= 0 && end <= len(source) {
			return source[start:end]
		}
		return tok.Text
	default:
		return tok.Text
	}
}

func spaced(prev, cur tokenizer.Kind) bool {
	switch cur {
	case tokenizer.Comma, tokenizer.Semi, tokenizer.RParen, tokenizer.Colon, tokenizer.Assign:
		return false
	}
	switch prev {
	case tokenizer.LParen, tokenizer.Assign, tokenizer.Semi, tokenizer.Colon:
		return false
	}
	if cur == tokenizer.LParen {
		return false
	}
	return true
}

func trailingComment(src string) string {
	inStr := false
	for i := 0; i < len(src); i++ {
		if src[i] == '"' {
			if inStr && i+1 < len(src) && src[i+1] == '"' {
				i++
				continue
			}
			inStr = !inStr
			continue
		}
		if !inStr && i+1 < len(src) && src[i] == '/' && src[i+1] == '/' {
			return strings.TrimSpace(src[i:])
		}
	}
	return ""
}
