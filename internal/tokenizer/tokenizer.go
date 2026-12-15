// Package tokenizer zerlegt eine COMAL-Zeile in Token.
// Kommentare ab // entfallen. Spalte ist der Byte-Offset ab 1.
package tokenizer

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Kind ist die Art eines Tokens.
type Kind int

const (
	EOF Kind = iota
	Num
	Str
	Ident
	Plus
	Minus
	Star
	Slash
	Power
	Assign
	Eq
	Lt
	Le
	Gt
	Ge
	Ne
	LParen
	RParen
	Comma
	Semi
	Colon
	Abs
	And
	Append
	Atn
	Auto
	Case
	Chr
	Close
	Closed
	Con
	Cos
	Data
	Del
	Dim
	Div
	Do
	Downto
	Elif
	Else
	End
	EndCase
	EndFor
	EndFunc
	EndIf
	EndProc
	EndWhile
	EndTrap
	Esc
	Eod
	ErrLine
	ErrText
	EofKw
	Exec
	Exit
	Exp
	False
	File
	For
	Func
	Goto
	Handler
	If
	Import
	In
	Input
	IntKw
	Len
	List
	Load
	Log
	Merge
	Mod
	New
	Next
	Not
	Of
	Open
	Or
	Ord
	Otherwise
	Page
	Peek
	Poke
	Print
	Proc
	Random
	Randomize
	Read
	ReadOnly
	WriteOnly
	Ref
	Repeat
	Renum
	Restore
	Return
	Retry
	Rnd
	Run
	Save
	Scan
	Sgn
	Sin
	Sqr
	Step
	Stop
	StrFunc
	Sys
	Tab
	Tan
	Then
	To
	Trap
	True
	Until
	Using
	Val
	When
	While
	Write
	Zone
)

// Token ist ein Stück einer Zeile.
type Token struct {
	Kind   Kind
	Text   string
	Column int
}

type Error struct {
	Column int
	Msg    string
}

func (e *Error) Error() string {
	return fmt.Sprintf("Spalte %d: %s", e.Column, e.Msg)
}

var (
	keywords map[string]Kind
	kindText map[Kind]string
)

func init() {
	kindText = map[Kind]string{
		EOF:    "EOF",
		Num:    "Zahl",
		Str:    "Zeichenkette",
		Ident:  "Name",
		Plus:   "+",
		Minus:  "-",
		Star:   "*",
		Slash:  "/",
		Power:  "^",
		Assign: ":=",
		Eq:     "=",
		Lt:     "<",
		Le:     "<=",
		Gt:     ">",
		Ge:     ">=",
		Ne:     "<>",
		LParen: "(",
		RParen: ")",
		Comma:  ",",
		Semi:   ";",
		Colon:  ":",
	}
	list := []struct {
		k Kind
		s string
	}{
		{Abs, "ABS"}, {And, "AND"}, {Append, "APPEND"}, {Atn, "ATN"}, {Auto, "AUTO"},
		{Case, "CASE"}, {Chr, "CHR$"}, {Close, "CLOSE"}, {Closed, "CLOSED"}, {Con, "CON"}, {Cos, "COS"},
		{Data, "DATA"}, {Del, "DEL"}, {Dim, "DIM"}, {Div, "DIV"}, {Do, "DO"}, {Downto, "DOWNTO"},
		{Elif, "ELIF"}, {Else, "ELSE"}, {End, "END"}, {EndCase, "ENDCASE"}, {EndFor, "ENDFOR"},
		{EndFunc, "ENDFUNC"}, {EndIf, "ENDIF"}, {EndProc, "ENDPROC"}, {EndWhile, "ENDWHILE"}, {EndTrap, "ENDTRAP"}, {Esc, "ESC"},
		{Eod, "EOD"}, {EofKw, "EOF"}, {ErrLine, "ERRLINE"}, {ErrText, "ERRTEXT$"},
		{Exec, "EXEC"}, {Exit, "EXIT"}, {Exp, "EXP"},
		{False, "FALSE"}, {File, "FILE"}, {For, "FOR"}, {Func, "FUNC"}, {Goto, "GOTO"}, {Handler, "HANDLER"},
		{If, "IF"}, {Import, "IMPORT"}, {In, "IN"}, {Input, "INPUT"}, {IntKw, "INT"},
		{Len, "LEN"}, {List, "LIST"}, {Load, "LOAD"}, {Log, "LOG"}, {Merge, "MERGE"},
		{Mod, "MOD"}, {New, "NEW"}, {Next, "NEXT"}, {Not, "NOT"}, {Of, "OF"},
		{Open, "OPEN"}, {Or, "OR"}, {Ord, "ORD"}, {Otherwise, "OTHERWISE"}, {Page, "PAGE"},
		{Peek, "PEEK"}, {Poke, "POKE"}, {Print, "PRINT"}, {Proc, "PROC"},
		{Random, "RANDOM"}, {Randomize, "RANDOMIZE"}, {Read, "READ"}, {ReadOnly, "READONLY"}, {WriteOnly, "WRITEONLY"},
		{Ref, "REF"}, {Repeat, "REPEAT"}, {Renum, "RENUM"}, {Restore, "RESTORE"}, {Return, "RETURN"}, {Retry, "RETRY"},
		{Rnd, "RND"}, {Run, "RUN"}, {Save, "SAVE"}, {Scan, "SCAN"},
		{Sgn, "SGN"}, {Sin, "SIN"}, {Sqr, "SQR"}, {Step, "STEP"}, {Stop, "STOP"},
		{StrFunc, "STR$"}, {Sys, "SYS"}, {Tab, "TAB"}, {Tan, "TAN"}, {Then, "THEN"}, {To, "TO"}, {Trap, "TRAP"},
		{True, "TRUE"}, {Until, "UNTIL"}, {Using, "USING"}, {Val, "VAL"},
		{When, "WHEN"}, {While, "WHILE"}, {Write, "WRITE"}, {Zone, "ZONE"},
	}
	keywords = make(map[string]Kind, len(list))
	for _, it := range list {
		keywords[it.s] = it.k
		kindText[it.k] = it.s
	}
}

func (k Kind) String() string {
	if s, ok := kindText[k]; ok {
		return s
	}
	return fmt.Sprintf("token(%d)", int(k))
}

// Tokenize liest eine Zeile. Eine leere Zeile oder ein reiner Kommentar ergibt keine Token.
func Tokenize(line string) ([]Token, error) {
	line = strings.TrimRight(line, "\r\n")
	l := &lexer{src: line}
	var out []Token
	for {
		tok, err := l.next()
		if err != nil {
			return nil, err
		}
		if tok.Kind == EOF {
			return out, nil
		}
		out = append(out, tok)
	}
}

// IsLineNumber meldet, ob tok eine reine Ganzzahl von 1 bis 9999 ist.
// outOfRange ist gesetzt, wenn die Zeichen eine Ganzzahl sind, der Wert aber nicht erlaubt ist.
func IsLineNumber(tok Token) (n int, ok bool, outOfRange bool) {
	if tok.Kind != Num {
		return 0, false, false
	}
	for _, r := range tok.Text {
		if r < '0' || r > '9' {
			return 0, false, false
		}
	}
	v := 0
	for _, r := range tok.Text {
		v = v*10 + int(r-'0')
		if v > 9999 {
			return 0, false, true
		}
	}
	if v < 1 {
		return 0, false, true
	}
	return v, true, false
}

type lexer struct {
	src string
	pos int
}

func (l *lexer) peek() rune {
	if l.pos >= len(l.src) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.src[l.pos:])
	return r
}

func (l *lexer) bump() rune {
	r, w := utf8.DecodeRuneInString(l.src[l.pos:])
	l.pos += w
	return r
}

func (l *lexer) col() int {
	return l.pos + 1
}

func (l *lexer) err(col int, msg string) error {
	return &Error{Column: col, Msg: msg}
}

func (l *lexer) next() (Token, error) {
	for {
		r := l.peek()
		if r == 0 {
			return Token{Kind: EOF}, nil
		}
		if r == ' ' || r == '\t' {
			l.bump()
			continue
		}
		break
	}
	start := l.pos
	r := l.bump()
	switch r {
	case '"':
		return l.string(start)
	case '+':
		return Token{Plus, "+", start + 1}, nil
	case '-':
		return Token{Minus, "-", start + 1}, nil
	case '*':
		return Token{Star, "*", start + 1}, nil
	case '/':
		if l.peek() == '/' {
			l.pos = len(l.src)
			return Token{Kind: EOF}, nil
		}
		return Token{Slash, "/", start + 1}, nil
	case '^', '↑':
		return Token{Power, "^", start + 1}, nil
	case '(':
		return Token{LParen, "(", start + 1}, nil
	case ')':
		return Token{RParen, ")", start + 1}, nil
	case ',':
		return Token{Comma, ",", start + 1}, nil
	case ';':
		return Token{Semi, ";", start + 1}, nil
	case ':':
		if l.peek() == '=' {
			l.bump()
			return Token{Assign, ":=", start + 1}, nil
		}
		return Token{Colon, ":", start + 1}, nil
	case '=':
		return Token{Eq, "=", start + 1}, nil
	case '<':
		if l.peek() == '=' {
			l.bump()
			return Token{Le, "<=", start + 1}, nil
		}
		if l.peek() == '>' {
			l.bump()
			return Token{Ne, "<>", start + 1}, nil
		}
		return Token{Lt, "<", start + 1}, nil
	case '>':
		if l.peek() == '=' {
			l.bump()
			return Token{Ge, ">=", start + 1}, nil
		}
		return Token{Gt, ">", start + 1}, nil
	default:
		if isDigit(r) || (r == '.' && isDigit(l.peek())) {
			l.pos = start
			return l.number()
		}
		if isLetter(r) {
			l.pos = start
			return l.ident()
		}
		return Token{}, l.err(start+1, fmt.Sprintf("unerwartetes Zeichen %q", r))
	}
}

func (l *lexer) string(start int) (Token, error) {
	var b strings.Builder
	for {
		r := l.peek()
		if r == 0 {
			return Token{}, l.err(start+1, "Zeichenkette nicht abgeschlossen")
		}
		l.bump()
		if r == '"' {
			if l.peek() == '"' {
				l.bump()
				b.WriteByte('"')
				continue
			}
			return Token{Str, b.String(), start + 1}, nil
		}
		b.WriteRune(r)
	}
}

func (l *lexer) number() (Token, error) {
	start := l.pos
	for isDigit(l.peek()) {
		l.bump()
	}
	if l.peek() == '.' {
		l.bump()
		for isDigit(l.peek()) {
			l.bump()
		}
	}
	if l.peek() == 'e' || l.peek() == 'E' {
		l.bump()
		if l.peek() == '+' || l.peek() == '-' {
			l.bump()
		}
		if !isDigit(l.peek()) {
			return Token{}, l.err(start+1, "ungültige Zahl")
		}
		for isDigit(l.peek()) {
			l.bump()
		}
	}
	return Token{Num, l.src[start:l.pos], start + 1}, nil
}

func (l *lexer) ident() (Token, error) {
	start := l.pos
	l.bump()
	for isLetter(l.peek()) || isDigit(l.peek()) {
		l.bump()
	}
	if l.peek() == '$' || l.peek() == '#' {
		l.bump()
	}
	text := l.src[start:l.pos]
	upper := strings.ToUpper(text)
	if k, ok := keywords[upper]; ok {
		return Token{k, upper, start + 1}, nil
	}
	return Token{Ident, upper, start + 1}, nil
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
