package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/common-nighthawk/go-figure"
	"github.com/spf13/pflag"
	"github.com/willie68/gocomal/internal/repl"
)

// Version is set via ldflags during build (e.g., by goreleaser).
var Version = "dev"

var errHelp = errors.New("help")

type options struct {
	path    string
	run     bool
	check   bool
	verbose bool
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	opt, err := parseArgs(args)
	if err != nil {
		if errors.Is(err, errHelp) {
			fmt.Fprint(os.Stdout, usageText())
			return 0
		}
		fmt.Fprintf(os.Stderr, "err: %v\n%s", err, usageText())
		return 1
	}

	restoreCursor := setBlockCursor()
	defer restoreCursor()

	if (!opt.run && !opt.check) || opt.verbose {
		figure.NewFigure("Go Comal", "", true).Print()
		fmt.Printf("Version %s\n", Version)
	}
	reader := bufio.NewReader(os.Stdin)
	session := repl.NewSession(os.Stdout)
	session.In = reader
	if opt.path != "" {
		if err := session.Load(opt.path); err != nil {
			fmt.Printf("err: %v\n", err)
			return 1
		}
	}
	if opt.check {
		if err := session.Scan(); err != nil {
			fmt.Printf("err: %v\n", err)
			return 1
		}
		return 0
	}
	if opt.run {
		if err := session.Run(); err != nil {
			fmt.Printf("err: %v\n", err)
			return 1
		}
		return 0
	}
	prompt := "READY>"
	for {
		fmt.Print(session.Prompt(prompt))
		prompt = ">"
		line, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println()
				return 0
			}
			fmt.Printf("err: %v\n", err)
			return 1
		}
		quit, err := session.ExecuteLine(line)
		if err != nil {
			fmt.Printf("err: %v\n", err)
		}
		if quit {
			return 0
		}
	}
}

func parseArgs(args []string) (options, error) {
	fs := pflag.NewFlagSet("gocomal", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	run := fs.BoolP("run", "r", false, "Programm laden, ausführen und beenden")
	check := fs.BoolP("check", "c", false, "Syntax und Struktur prüfen und beenden")
	verbose := fs.BoolP("verbose", "v", false, "Banner und Version auch bei --run und --check ausgeben")
	err := fs.Parse(acceptLong(args))
	if errors.Is(err, pflag.ErrHelp) {
		return options{}, errHelp
	}
	if err != nil {
		return options{}, fmt.Errorf("unbekannter Schalter: %s", err.Error())
	}
	rest := fs.Args()
	if len(rest) > 1 {
		return options{}, fmt.Errorf("nur eine Programmdatei")
	}
	opt := options{run: *run, check: *check, verbose: *verbose}
	if len(rest) == 1 {
		opt.path = rest[0]
	}
	if opt.run && opt.check {
		return options{}, fmt.Errorf("-run und -check schließen sich aus")
	}
	if opt.run && opt.path == "" {
		return options{}, fmt.Errorf("-run braucht eine Programmdatei")
	}
	if opt.check && opt.path == "" {
		return options{}, fmt.Errorf("-check braucht eine Programmdatei")
	}
	return opt, nil
}

// acceptLong lässt die dokumentierten Schalter -run und -check zu.
// pflag liest -run sonst als Kurzformen r, u und n.
func acceptLong(args []string) []string {
	out := append([]string(nil), args...)
	for i, a := range out {
		switch strings.ToLower(a) {
		case "-run":
			out[i] = "--run"
		case "-check":
			out[i] = "--check"
		}
	}
	return out
}

func usageText() string {
	fs := pflag.NewFlagSet("gocomal", pflag.ContinueOnError)
	fs.BoolP("run", "r", false, "Programm laden, ausführen und beenden")
	fs.BoolP("check", "c", false, "Syntax und Struktur prüfen und beenden")
	fs.BoolP("verbose", "v", false, "Banner und Version auch bei --run und --check ausgeben")
	var b strings.Builder
	fs.SetOutput(&b)
	fmt.Fprint(&b, "Aufruf: gocomal [-run|-check] [-v] [datei]\n\n")
	fmt.Fprint(&b, "  datei   COMAL-Programm laden\n")
	fs.PrintDefaults()
	return b.String()
}
