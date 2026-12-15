package runtime

import (
	"fmt"
	"os"
	"os/signal"
	"sync/atomic"
)

// escapeReq wird von Strg+C gesetzt und zwischen den Anweisungen gelesen.
var escapeReq int32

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
