package runtime

import (
	"fmt"

	"github.com/willie68/gocomal/internal/parser"
)

func (m *machine) doTrace(s *parser.TraceStmt) error {
	m.env.root().trace = s.On
	return nil
}

func (m *machine) doPage() error {
	fmt.Fprint(m.out, "\x1b[2J\x1b[H")
	return nil
}

func (m *machine) doCursor(s *parser.CursorStmt) error {
	col, err := m.evalInt(s.Col)
	if err != nil {
		return err
	}
	row, err := m.evalInt(s.Row)
	if err != nil {
		return err
	}
	if col < 0 || row < 0 || col > 32767 || row > 32767 {
		return fmt.Errorf("CURSOR außerhalb")
	}
	fmt.Fprintf(m.out, "\x1b[%d;%dH", row+1, col+1)
	return nil
}
