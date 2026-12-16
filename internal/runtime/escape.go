package runtime

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"time"
)

// escapeReq wird von Strg+C gesetzt und zwischen den Anweisungen gelesen.
var escapeReq int32

var errInterrupted = errors.New("unterbrochen")

// RequestEscape meldet einen Tastenabbruch, wie Strg+C ihn setzt.
func RequestEscape() {
	atomic.StoreInt32(&escapeReq, 1)
}

// ClearEscape verwirft einen gemerkten Tastenabbruch.
func ClearEscape() {
	clearEscape()
}

// TakeEscape meldet und verwirft einen Tastenabbruch.
func TakeEscape() bool {
	return atomic.SwapInt32(&escapeReq, 0) != 0
}

// ArmEscape fängt Strg+C, bis die zurückgegebene Funktion aufgerufen wird.
func ArmEscape() func() {
	return armEscape()
}

func clearEscape() {
	atomic.StoreInt32(&escapeReq, 0)
}

// armEscape fängt Strg+C, solange ein Programm läuft. Danach gilt wieder das übliche Beenden.
func armEscape() func() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-ch:
				atomic.StoreInt32(&escapeReq, 1)
			case <-done:
				signal.Stop(ch)
				return
			}
		}
	}()
	return func() { close(done) }
}

// escapeHit meldet einen Tastenabbruch. TRAP ESC- verwirft ihn.
func (m *machine) escapeHit() bool {
	if atomic.SwapInt32(&escapeReq, 0) == 0 {
		return false
	}
	if !m.escOn {
		return false
	}
	fmt.Fprintln(m.out, "STOP")
	return true
}

// IsEscape meldet den Abbruch durch Strg+C.
func IsEscape(err error) bool {
	return errors.Is(err, errEscape)
}

// ReadInputLine liest eine Zeile. Strg+C liefert errEscape.
func ReadInputLine(br *bufio.Reader, raw io.Reader) (string, error) {
	if br == nil {
		return "", fmt.Errorf("keine Eingabe")
	}
	if atomic.LoadInt32(&escapeReq) != 0 {
		atomic.StoreInt32(&escapeReq, 0)
		return "", errEscape
	}
	line, err := readInterruptible(br, raw, func() bool {
		return atomic.LoadInt32(&escapeReq) != 0
	})
	if errors.Is(err, errInterrupted) {
		atomic.StoreInt32(&escapeReq, 0)
		return "", errEscape
	}
	if err != nil && line == "" {
		return "", fmt.Errorf("Eingabeende")
	}
	return line, nil
}

func readInterruptible(br *bufio.Reader, raw io.Reader, stop func() bool) (string, error) {
	type got struct {
		line string
		err  error
	}
	ch := make(chan got, 1)
	go func() {
		line, err := br.ReadString('\n')
		ch <- got{line, err}
	}()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case g := <-ch:
			line := strings.TrimRight(g.line, "\r\n")
			if stop() {
				return "", errInterrupted
			}
			if g.err != nil && line == "" {
				return "", g.err
			}
			return line, nil
		case <-tick.C:
			if !stop() {
				continue
			}
			f := interruptReader(raw)
			select {
			case <-ch:
			case <-time.After(150 * time.Millisecond):
			}
			resumeFile(f)
			return "", errInterrupted
		}
	}
}

func interruptReader(raw io.Reader) *os.File {
	if f, ok := raw.(*os.File); ok {
		interruptFile(f)
		return f
	}
	if _, ok := raw.(*bufio.Reader); ok {
		interruptFile(os.Stdin)
		return os.Stdin
	}
	return nil
}
