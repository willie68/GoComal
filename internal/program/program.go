// Package program hält das COMAL-Programm als nummerierte Quellzeilen.
package program

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"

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
	lines map[int]Line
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
	end := tokens[0].Column - 1 + len(tokens[0].Text)
	if end > len(line) {
		end = len(line)
	}
	rest := strings.TrimSpace(line[end:])
	if rest == "" {
		return Class{Kind: KindDelete, Number: n}, nil
	}
	return Class{Kind: KindStore, Number: n, Source: line, Tokens: tokens[1:]}, nil
}

func (p *Program) Set(number int, source string) {
	p.lines[number] = Line{Number: number, Source: source}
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
		updated[i] = Line{Number: next, Source: replaceLineNumber(ln.Source, next)}
		next += step
	}
	p.SetLines(updated)
	return nil
}

func replaceLineNumber(source string, number int) string {
	tokens, err := tokenizer.Tokenize(source)
	if err != nil || len(tokens) == 0 {
		return fmt.Sprintf("%d %s", number, strings.TrimSpace(source))
	}
	if _, ok, _ := tokenizer.IsLineNumber(tokens[0]); !ok {
		return fmt.Sprintf("%d %s", number, strings.TrimSpace(source))
	}
	end := tokens[0].Column - 1 + len(tokens[0].Text)
	if end > len(source) {
		end = len(source)
	}
	return fmt.Sprintf("%d%s", number, source[end:])
}

func (p *Program) Clear() {
	p.lines = map[int]Line{}
}

func (p *Program) SetLines(lines []Line) {
	p.lines = map[int]Line{}
	for _, ln := range lines {
		p.lines[ln.Number] = ln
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
	src = string(bytes.TrimPrefix([]byte(src), []byte{0xEF, 0xBB, 0xBF}))
	sc := bufio.NewScanner(strings.NewReader(src))
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 1024*1024)
	acc := map[int]Line{}
	fileLine := 0
	for sc.Scan() {
		fileLine++
		text := sc.Text()
		if strings.TrimSpace(text) == "" {
			continue
		}
		class, err := Classify(text)
		if err != nil {
			return nil, fmt.Errorf("Datei Zeile %d: %w", fileLine, err)
		}
		switch class.Kind {
		case KindStore:
			acc[class.Number] = Line{Number: class.Number, Source: class.Source}
		case KindDelete:
			delete(acc, class.Number)
		default:
			return nil, fmt.Errorf("Datei Zeile %d: Zeilennummer fehlt", fileLine)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	p := &Program{lines: acc}
	return p.Lines(), nil
}

// ParseFile liest eine Textdatei wie ParseSource.
func ParseFile(path string) ([]Line, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Datei %s: %w", path, err)
	}
	return ParseSource(string(b))
}
