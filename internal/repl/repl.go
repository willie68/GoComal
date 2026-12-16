// Package repl ist die Kommandozeile: Programmzeilen, Direktmodus, LOAD und RUN.
package repl

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"

	"os"

	"github.com/willie68/gocomal/internal/listing"
	"github.com/willie68/gocomal/internal/parser"
	"github.com/willie68/gocomal/internal/program"
	"github.com/willie68/gocomal/internal/runtime"
	"github.com/willie68/gocomal/internal/tokenizer"
)

// Session hält Programm und Variablen zwischen den Eingaben.
type Session struct {
	Program  *program.Program
	Env      *runtime.Env
	Out      io.Writer
	In       io.Reader
	auto     bool
	autoNext int
	autoStep int
	lastFile string
	worlds   map[string]*world
	world    string
}

type world struct {
	prog *program.Program
	env  *runtime.Env
	last string
}

// Prompt ist die nächste Eingabeaufforderung. Im AUTO-Modus ist das die Zeilennummer.
func (s *Session) Prompt(fallback string) string {
	if s.auto {
		return fmt.Sprintf("%d ", s.autoNext)
	}
	return fallback
}

func NewSession(out io.Writer) *Session {
	if out == nil {
		out = io.Discard
	}
	return &Session{Program: program.New(), Env: runtime.NewEnv(), Out: out}
}

// ExecuteLine verarbeitet eine Zeile. quit ist wahr bei EXIT.
func (s *Session) ExecuteLine(line string) (bool, error) {
	if s.auto {
		return s.autoEnter(line)
	}
	return s.execute(line)
}

func (s *Session) autoEnter(line string) (bool, error) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		s.auto = false
		return false, nil
	}
	n, has, err := leadingLineNumber(trimmed)
	if err != nil {
		return false, err
	}
	offered := s.autoNext
	if !has {
		if offered > 9999 {
			s.auto = false
			return false, fmt.Errorf("Zeilennummer muss zwischen 1 und 9999 liegen")
		}
		trimmed = fmt.Sprintf("%d %s", offered, trimmed)
		n = offered
	}
	quit, err := s.execute(trimmed)
	if err == nil && n == offered {
		s.advanceAuto()
	}
	return quit, err
}

func (s *Session) advanceAuto() {
	next := s.autoNext + s.autoStep
	if next > 9999 {
		s.auto = false
		return
	}
	s.autoNext = next
}

func leadingLineNumber(line string) (int, bool, error) {
	tokens, err := tokenizer.Tokenize(line)
	if err != nil || len(tokens) == 0 {
		return 0, false, err
	}
	n, ok, bad := tokenizer.IsLineNumber(tokens[0])
	if bad {
		return 0, true, fmt.Errorf("Zeilennummer muss zwischen 1 und 9999 liegen")
	}
	return n, ok, nil
}

func (s *Session) execute(line string) (bool, error) {
	if path, ok, err := fileCommand(line, "LOAD"); ok {
		if err != nil {
			return false, err
		}
		if path == "" {
			path = s.lastFile
		}
		if path == "" {
			return false, fmt.Errorf("Dateiname fehlt")
		}
		if err := s.load(path); err != nil {
			return false, err
		}
		s.lastFile = path
		return false, nil
	}
	if path, ok, err := fileCommand(line, "SAVE"); ok {
		if err != nil {
			return false, err
		}
		if path == "" {
			path = s.lastFile
		}
		if path == "" {
			return false, fmt.Errorf("Dateiname fehlt")
		}
		if err := s.save(path); err != nil {
			return false, err
		}
		s.lastFile = path
		return false, nil
	}
	if path, ok, err := fileCommand(line, "ENTER"); ok {
		if err != nil {
			return false, err
		}
		if path == "" {
			return false, fmt.Errorf("Dateiname fehlt")
		}
		return false, s.enter(path)
	}
	class, err := program.Classify(line)
	if err != nil {
		return false, fmt.Errorf("Syntaxfehler: %s", err.Error())
	}
	switch class.Kind {
	case program.KindEmpty:
		return false, nil
	case program.KindDelete:
		s.Program.Delete(class.Number)
		s.Env.DropCont()
		return false, nil
	case program.KindStore:
		if _, err := parser.Parse(class.Tokens); err != nil {
			return false, fmt.Errorf("Syntaxfehler in %d: %s", class.Number, err.Error())
		}
		s.Program.Set(class.Number, class.Source)
		s.Env.DropCont()
		return false, nil
	default:
		return s.direct(class.Tokens)
	}
}

func (s *Session) direct(tokens []tokenizer.Token) (bool, error) {
	if len(tokens) == 0 {
		return false, nil
	}
	switch tokens[0].Kind {
	case tokenizer.Exit, tokenizer.Quit:
		if len(tokens) != 1 {
			return false, fmt.Errorf("Syntaxfehler: unerwartet: %s", tokens[1].Text)
		}
		s.Env.CloseFiles()
		return true, nil
	case tokenizer.EnvKw:
		return false, s.cmdEnv(tokens)
	case tokenizer.New:
		if len(tokens) != 1 {
			return false, fmt.Errorf("Syntaxfehler: unerwartet: %s", tokens[1].Text)
		}
		s.Program.Clear()
		s.Env.SetZone(0)
		s.Env.DropCont()
		s.Env.CloseFiles()
		return false, nil
	case tokenizer.List:
		from, to, name, file, err := listSpec(tokens)
		if err != nil {
			return false, err
		}
		lines := s.Program.Lines()
		if name != "" {
			from, to, err = listing.ProcSpan(lines, name)
			if err != nil {
				return false, err
			}
		}
		text := listing.FormatRange(lines, from, to)
		if file != "" {
			return false, writeListing(file, text)
		}
		return false, s.writeListing(text)
	case tokenizer.Auto:
		start, step, err := startStep(tokens)
		if err != nil {
			return false, err
		}
		s.auto = true
		s.autoNext = start
		s.autoStep = step
		return false, nil
	case tokenizer.Scan:
		if len(tokens) != 1 {
			return false, fmt.Errorf("Syntaxfehler: unerwartet: %s", tokens[1].Text)
		}
		return false, s.Scan()
	case tokenizer.Del, tokenizer.Delete:
		if isLineRange(tokens) {
			from, to, err := lineRange(tokens, true)
			if err != nil {
				return false, err
			}
			s.Program.DeleteRange(from, to)
			s.Env.DropCont()
			return false, nil
		}
		stmt, err := parser.Parse(tokens)
		if err != nil {
			return false, fmt.Errorf("Syntaxfehler: %s", err.Error())
		}
		return false, runtime.ExecuteInput(stmt, s.Env, s.Out, s.In)
	case tokenizer.Renum, tokenizer.Renumber:
		start, step, err := startStep(tokens)
		if err != nil {
			return false, err
		}
		err = s.Program.Renumber(start, step)
		if err == nil {
			s.Env.DropCont()
		}
		return false, err
	case tokenizer.Edit:
		return s.cmdEdit(tokens)
	case tokenizer.Con:
		if len(tokens) != 1 {
			return false, fmt.Errorf("Syntaxfehler: unerwartet: %s", tokens[1].Text)
		}
		return false, runtime.Continue(s.Env, s.Out, s.In)
	case tokenizer.Run:
		if len(tokens) != 1 {
			return false, fmt.Errorf("RUN lädt noch keine Datei")
		}
		return false, runtime.RunInput(s.Program, s.Env, s.Out, s.In)
	default:
		stmt, err := parser.Parse(tokens)
		if err != nil {
			return false, fmt.Errorf("Syntaxfehler: %s", err.Error())
		}
		return false, runtime.ExecuteInput(stmt, s.Env, s.Out, s.In)
	}
}

// Load ersetzt das Programm durch eine Textdatei.
func (s *Session) Load(path string) error {
	return s.load(path)
}

// Run führt das Programm im Speicher aus.
func (s *Session) Run() error {
	return runtime.RunInput(s.Program, s.Env, s.Out, s.In)
}

// Scan prüft Syntax und Struktur des Programms, ohne es auszuführen.
func (s *Session) Scan() error {
	return runtime.Scan(s.Program)
}

func (s *Session) load(path string) error {
	var lines []program.Line
	var err error
	if program.IsBinaryPath(path) {
		lines, err = program.ReadBinary(path)
	} else {
		lines, err = program.ParseFile(path)
	}
	if err != nil {
		return err
	}
	for _, ln := range lines {
		class, err := program.Classify(ln.Source)
		if err != nil {
			return err
		}
		if _, err := parser.Parse(class.Tokens); err != nil {
			return fmt.Errorf("Syntaxfehler in %d: %s", ln.Number, err.Error())
		}
	}
	s.Program.SetLines(lines)
	s.Env.DropCont()
	s.lastFile = path
	return nil
}

func (s *Session) bootWorlds() {
	if s.worlds != nil {
		return
	}
	s.world = "MAIN"
	s.worlds = map[string]*world{
		"MAIN": {prog: s.Program, env: s.Env, last: s.lastFile},
	}
}

func (s *Session) useWorld(name string) {
	s.bootWorlds()
	name = strings.ToUpper(name)
	cur := s.worlds[s.world]
	cur.prog = s.Program
	cur.env = s.Env
	cur.last = s.lastFile
	next, ok := s.worlds[name]
	if !ok {
		next = &world{prog: program.New(), env: runtime.NewEnv()}
		s.worlds[name] = next
	}
	s.world = name
	s.Program = next.prog
	s.Env = next.env
	s.lastFile = next.last
}

func (s *Session) cmdEnv(tokens []tokenizer.Token) error {
	s.bootWorlds()
	switch len(tokens) {
	case 1:
		names := make([]string, 0, len(s.worlds))
		for name := range s.worlds {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			mark := " "
			if name == s.world {
				mark = "*"
			}
			fmt.Fprintf(s.Out, "%s %s\n", mark, name)
		}
		return nil
	case 2:
		if tokens[1].Kind != tokenizer.Ident {
			return fmt.Errorf("Name erwartet")
		}
		s.useWorld(tokens[1].Text)
		return nil
	default:
		return fmt.Errorf("Syntaxfehler: ENV")
	}
}

func (s *Session) enter(path string) error {
	if program.IsBinaryPath(path) {
		return fmt.Errorf("ENTER liest nur Text")
	}
	lines, err := program.ParseFile(path)
	if err != nil {
		return err
	}
	for _, ln := range lines {
		class, err := program.Classify(ln.Source)
		if err != nil {
			return err
		}
		if class.Kind != program.KindStore {
			return fmt.Errorf("Zeile %d: ENTER erwartet Programmzeilen", ln.Number)
		}
		if _, err := parser.Parse(class.Tokens); err != nil {
			return fmt.Errorf("Syntaxfehler in %d: %s", ln.Number, err.Error())
		}
	}
	for _, ln := range lines {
		s.Program.Set(ln.Number, ln.Source)
	}
	s.Env.DropCont()
	return nil
}

func (s *Session) save(path string) error {
	var err error
	if program.IsBinaryPath(path) {
		err = program.WriteBinary(path, s.Program.Lines())
	} else {
		err = writeListing(path, listing.Format(s.Program.Lines()))
	}
	if err != nil {
		return err
	}
	s.lastFile = path
	return nil
}

func (s *Session) writeListing(text string) error {
	if text == "" {
		return nil
	}
	disarm := runtime.ArmEscape()
	defer disarm()
	runtime.ClearEscape()
	for _, line := range strings.Split(text, "\n") {
		if runtime.TakeEscape() {
			fmt.Fprintln(s.Out, "STOP")
			return nil
		}
		fmt.Fprintln(s.Out, line)
	}
	return nil
}

func (s *Session) cmdEdit(tokens []tokenizer.Token) (bool, error) {
	from, to, err := lineRange(tokens, false)
	if err != nil {
		return false, err
	}
	disarm := runtime.ArmEscape()
	defer disarm()
	runtime.ClearEscape()
	var br *bufio.Reader
	for _, ln := range s.Program.Lines() {
		if ln.Number < from || ln.Number > to {
			continue
		}
		if br == nil {
			br, err = s.editReader()
			if err != nil {
				return false, err
			}
		}
		if runtime.TakeEscape() {
			fmt.Fprintln(s.Out, "STOP")
			return false, nil
		}
		fmt.Fprintln(s.Out, ln.Source)
		repl, err := runtime.ReadInputLine(br, s.In)
		if runtime.IsEscape(err) {
			fmt.Fprintln(s.Out, "STOP")
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if strings.TrimSpace(repl) == "" {
			continue
		}
		quit, err := s.execute(repl)
		if quit || err != nil {
			return quit, err
		}
	}
	return false, nil
}

func (s *Session) editReader() (*bufio.Reader, error) {
	if s.In == nil {
		return nil, fmt.Errorf("keine Eingabe")
	}
	if br, ok := s.In.(*bufio.Reader); ok {
		return br, nil
	}
	return bufio.NewReader(s.In), nil
}

func writeListing(path, text string) error {
	if text != "" {
		text += "\n"
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return fmt.Errorf("Datei %s: %w", path, err)
	}
	return nil
}

// listSpec liest LIST [bereich|name] [,"datei"].
func listSpec(tokens []tokenizer.Token) (from, to int, name, file string, err error) {
	rest := tokens[1:]
	if len(rest) == 0 {
		return 1, 9999, "", "", nil
	}
	if rest[0].Kind == tokenizer.Str && len(rest) == 1 {
		if rest[0].Text == "" {
			return 0, 0, "", "", fmt.Errorf("Dateiname fehlt")
		}
		return 1, 9999, "", rest[0].Text, nil
	}
	head, file, err := splitListFile(rest)
	if err != nil {
		return 0, 0, "", "", err
	}
	if len(head) == 1 && head[0].Kind == tokenizer.Ident {
		return 0, 0, head[0].Text, file, nil
	}
	if len(head) == 0 {
		return 0, 0, "", "", fmt.Errorf("Syntaxfehler: LIST")
	}
	from, to, err = lineRange(append([]tokenizer.Token{tokens[0]}, head...), false)
	return from, to, "", file, err
}

func splitListFile(rest []tokenizer.Token) (head []tokenizer.Token, file string, err error) {
	for i, t := range rest {
		if t.Kind != tokenizer.Comma {
			continue
		}
		if i+2 != len(rest) || rest[i+1].Kind != tokenizer.Str {
			return nil, "", fmt.Errorf("Syntaxfehler: LIST")
		}
		if rest[i+1].Text == "" {
			return nil, "", fmt.Errorf("Dateiname fehlt")
		}
		return rest[:i], rest[i+1].Text, nil
	}
	return rest, "", nil
}

// fileCommand erkennt LOAD oder SAVE. ok ist auch dann wahr, wenn der Dateiname fehlt.
// Bei LOAD wird eine C64-Gerätenummer (`LOAD "datei", 8`) ignoriert.
func fileCommand(line, word string) (path string, ok bool, err error) {
	s := strings.TrimSpace(line)
	if s == "" || (s[0] >= '0' && s[0] <= '9') {
		return "", false, nil
	}
	i := 0
	for i < len(s) && s[i] != ' ' && s[i] != '\t' {
		i++
	}
	if !strings.EqualFold(s[:i], word) {
		return "", false, nil
	}
	rest := strings.TrimSpace(s[i:])
	if rest == "" {
		return "", true, nil
	}
	toks, terr := tokenizer.Tokenize(rest)
	if terr == nil && len(toks) >= 1 && toks[0].Kind == tokenizer.Str {
		switch {
		case len(toks) == 1:
			return toks[0].Text, true, nil
		case len(toks) == 3 && toks[1].Kind == tokenizer.Comma && toks[2].Kind == tokenizer.Num:
			return toks[0].Text, true, nil
		default:
			return "", true, fmt.Errorf("Syntaxfehler: %s", word)
		}
	}
	if strings.HasPrefix(rest, `"`) {
		return "", true, fmt.Errorf("Zeichenkette nicht abgeschlossen")
	}
	return rest, true, nil
}

func lineRange(tokens []tokenizer.Token, required bool) (int, int, error) {
	rest := tokens[1:]
	switch {
	case len(rest) == 0 && !required:
		return 1, 9999, nil
	case len(rest) == 1 && rest[0].Kind == tokenizer.Num:
		n, err := lineNum(rest[0])
		return n, n, err
	case len(rest) == 2 && rest[0].Kind == tokenizer.Minus && rest[1].Kind == tokenizer.Num:
		n, err := lineNum(rest[1])
		return 1, n, err
	case len(rest) == 2 && rest[0].Kind == tokenizer.Num && rest[1].Kind == tokenizer.Minus:
		n, err := lineNum(rest[0])
		return n, 9999, err
	case len(rest) == 3 && rest[0].Kind == tokenizer.Num && rest[1].Kind == tokenizer.Minus && rest[2].Kind == tokenizer.Num:
		from, err := lineNum(rest[0])
		if err != nil {
			return 0, 0, err
		}
		to, err := lineNum(rest[2])
		if err != nil {
			return 0, 0, err
		}
		if from > to {
			return 0, 0, fmt.Errorf("Bereich leer")
		}
		return from, to, nil
	default:
		if required && len(rest) == 0 {
			return 0, 0, fmt.Errorf("%s braucht einen Zeilenbereich", tokens[0].Text)
		}
		return 0, 0, fmt.Errorf("Syntaxfehler: %s", tokens[0].Text)
	}
}

func startStep(tokens []tokenizer.Token) (int, int, error) {
	rest := tokens[1:]
	switch {
	case len(rest) == 0:
		return 10, 10, nil
	case len(rest) == 1 && rest[0].Kind == tokenizer.Num:
		start, err := lineNum(rest[0])
		return start, 10, err
	case len(rest) == 2 && rest[0].Kind == tokenizer.Comma && rest[1].Kind == tokenizer.Num:
		step, err := lineNum(rest[1])
		return 10, step, err
	case len(rest) == 3 && rest[0].Kind == tokenizer.Num && rest[1].Kind == tokenizer.Comma && rest[2].Kind == tokenizer.Num:
		start, err := lineNum(rest[0])
		if err != nil {
			return 0, 0, err
		}
		step, err := lineNum(rest[2])
		return start, step, err
	default:
		return 0, 0, fmt.Errorf("Syntaxfehler: %s", tokens[0].Text)
	}
}

func isLineRange(tokens []tokenizer.Token) bool {
	rest := tokens[1:]
	switch {
	case len(rest) == 0:
		return true
	case len(rest) == 1 && rest[0].Kind == tokenizer.Num:
		return true
	case len(rest) == 2 && rest[0].Kind == tokenizer.Minus && rest[1].Kind == tokenizer.Num:
		return true
	case len(rest) == 2 && rest[0].Kind == tokenizer.Num && rest[1].Kind == tokenizer.Minus:
		return true
	case len(rest) == 3 && rest[0].Kind == tokenizer.Num && rest[1].Kind == tokenizer.Minus && rest[2].Kind == tokenizer.Num:
		return true
	default:
		return false
	}
}

func lineNum(tok tokenizer.Token) (int, error) {
	n, ok, _ := tokenizer.IsLineNumber(tok)
	if !ok {
		return 0, fmt.Errorf("Zeilennummer muss zwischen 1 und 9999 liegen")
	}
	return n, nil
}
