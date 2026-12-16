// Package program hält das COMAL-Programm als nummerierte Quellzeilen.
package program

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/willie68/gocomal/internal/parser"
	"github.com/willie68/gocomal/internal/tokenizer"
)

const (
	KindEmpty  = "empty"
	KindDirect = "direct"
	KindStore  = "store"
	KindDelete = "delete"
)

// Line ist eine gespeicherte Programmzeile inklusive Zeilennummer im Quelltext.
type Line struct {
	Number int
	Source string
	lex    *Class
}

// Class ist das Ergebnis der Zeilenanalyse für die REPL.
type Class struct {
	Kind   string
	Number int
	Source string
	Tokens []tokenizer.Token
}

// Program ist der Programmspeicher. Zeilennummern sind eindeutig.
type Program struct {
	lines    map[int]Line
	LastFile string // Letztes erfolgreiches LOAD, SAVE oder RUN mit Dateinamen.
}

func New() *Program {
	return &Program{lines: map[int]Line{}}
}

// Classify ordnet eine Eingabezeile zu.
func Classify(line string) (Class, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return Class{Kind: KindEmpty}, nil
	}
	tokens, err := tokenizer.Tokenize(line)
	if err != nil {
		return Class{}, err
	}
	if len(tokens) == 0 {
		return Class{Kind: KindEmpty}, nil
	}
	n, ok, bad := tokenizer.IsLineNumber(tokens[0])
	if bad {
		return Class{}, fmt.Errorf("Zeilennummer muss zwischen 1 und 9999 liegen")
	}
	if !ok {
		return Class{Kind: KindDirect, Source: line, Tokens: tokens}, nil
	}
	if len(line) == len(tokens[0].Text) {
		return Class{Kind: KindDelete, Number: n}, nil
	}
	return Class{Kind: KindStore, Number: n, Source: line, Tokens: tokens[1:]}, nil
}

// Line übernimmt die bereits tokenisierte Programmzeile.
func (c Class) Line() Line {
	return Line{Number: c.Number, Source: c.Source, lex: &c}
}

func (ln *Line) tokenize() error {
	if ln.lex != nil && ln.lex.Source == ln.Source {
		return nil
	}
	c, err := Classify(ln.Source)
	if err != nil {
		return fmt.Errorf("Syntaxfehler in %d: %w", ln.Number, err)
	}
	ln.lex = &c
	return nil
}

// Parse teilt die unveränderlichen Token zwischen LIST, Syntaxprüfung und RUN.
// Der Linker trägt Sprungziele ein, daher bekommt jeder Lauf einen eigenen Baum.
func (ln Line) Parse() (parser.Stmt, []tokenizer.Token, error) {
	if err := ln.tokenize(); err != nil {
		return nil, nil, err
	}
	stmt, err := parser.Parse(ln.lex.Tokens)
	if err != nil {
		return nil, nil, fmt.Errorf("Syntaxfehler in %d: %w", ln.Number, err)
	}
	return stmt, ln.lex.Tokens, nil
}

func (p *Program) Store(ln Line) {
	p.lines[ln.Number] = ln
}

// Set übernimmt auch ungeprüften Quelltext. Die Syntax prüft erst Parse.
func (p *Program) Set(number int, source string) {
	p.Store(Line{Number: number, Source: source})
}

func (p *Program) Delete(number int) {
	delete(p.lines, number)
}

// DeleteRange löscht die Zeilen von from bis to einschließlich.
func (p *Program) DeleteRange(from, to int) {
	for n := range p.lines {
		if n >= from && n <= to {
			delete(p.lines, n)
		}
	}
}

// Renumber nummeriert die Zeilen neu. start und step müssen mindestens 1 sein.
func (p *Program) Renumber(start, step int) error {
	if start < 1 || step < 1 {
		return fmt.Errorf("Start und Schrittweite müssen mindestens 1 sein")
	}
	lines := p.Lines()
	next := start
	updated := make([]Line, len(lines))
	for i, ln := range lines {
		if next > 9999 {
			return fmt.Errorf("Zeilennummer muss zwischen 1 und 9999 liegen")
		}
		body := ln.Body()
		if body == ln.Source {
			body = " " + strings.TrimSpace(body)
		}
		updated[i] = Line{Number: next, Source: fmt.Sprintf("%d%s", next, body)}
		if err := updated[i].tokenize(); err != nil {
			return err
		}
		next += step
	}
	p.SetLines(updated)
	return nil
}

// Body liefert den unveränderten Text hinter der Zeilennummer.
func (ln Line) Body() string {
	src := strings.TrimLeft(ln.Source, " \t")
	body := strings.TrimLeft(src, "0123456789")
	if body == src {
		return ln.Source
	}
	return body
}

func (p *Program) Clear() {
	p.lines = map[int]Line{}
}

func (p *Program) SetLines(lines []Line) {
	p.Clear()
	for _, ln := range lines {
		p.Store(ln)
	}
}

// Lines liefert die Zeilen aufsteigend nach Nummer.
func (p *Program) Lines() []Line {
	nums := make([]int, 0, len(p.lines))
	for n := range p.lines {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	out := make([]Line, len(nums))
	for i, n := range nums {
		out[i] = p.lines[n]
	}
	return out
}

// List ist die Anzeige des Programms, Zeilen durch Newline getrennt.
func (p *Program) List() string {
	lines := p.Lines()
	parts := make([]string, len(lines))
	for i, ln := range lines {
		parts[i] = ln.Source
	}
	return strings.Join(parts, "\n")
}

// ParseSource liest Programmtext. Leerzeilen entfallen. Dieselbe Nummer ersetzt die vorherige Zeile.
func ParseSource(src string) ([]Line, error) {
	return parseText(strings.NewReader(src))
}

func parseText(r io.Reader) ([]Line, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 4096), maxLineBytes)
	p := New()
	fileLine := 0
	for sc.Scan() {
		fileLine++
		text := sc.Text()
		if fileLine == 1 {
			text = strings.TrimPrefix(text, "\uFEFF")
		}
		if strings.TrimSpace(text) == "" {
			continue
		}
		class, err := Classify(text)
		if err != nil {
			return nil, fmt.Errorf("Datei Zeile %d: %w", fileLine, err)
		}
		switch class.Kind {
		case KindStore:
			p.Store(class.Line())
		case KindDelete:
			p.Delete(class.Number)
		default:
			return nil, fmt.Errorf("Datei Zeile %d: Zeilennummer fehlt", fileLine)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return p.Lines(), nil
}

// ReadFile liest den Programmtext oder bei .ccml das Binärformat.
func ReadFile(path string) ([]Line, error) {
	if !IsBinaryPath(path) {
		return ParseFile(path)
	}
	lines, err := ReadBinary(path)
	if err != nil {
		return nil, err
	}
	// Im Binärformat sind nur Nummer und Quelltext enthalten.
	for i := range lines {
		if err := lines[i].tokenize(); err != nil {
			return nil, err
		}
	}
	return lines, nil
}

// ParseFile liest eine Textdatei wie ParseSource.
func ParseFile(path string) ([]Line, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("Datei %s: %w", path, err)
	}
	defer f.Close()
	return parseText(f)
}
