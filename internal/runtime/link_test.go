package runtime

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/willie68/gocomal/internal/program"
)

func TestLinkInlineReferences(t *testing.T) {
	// RESTORE überspringt auch DATA auf der Zeile der Marke. Nicht
	// ausgeführte Kurzformen liefern ihre Daten trotzdem genau einmal.
	mustRun(t, `
10 NULL; IF 1 THEN GOTO ziel
20 PRINT "falsch"
30 IF 0 THEN ziel:; DATA 1,2
40 NULL; IF 1 THEN FOR i#:=1 TO 1 DO RESTORE ziel
50 READ a,b,c
60 PRINT a; b; c
70 PRINT EOD
80 RESTORE; READ a; PRINT a
90 WHILE 0 DO IF 1 THEN DATA 3,4; DATA 5
100 ende:; RESTORE ende; PRINT EOD
`, "3 4 5\n1\n1\n1\n")
}

func TestLinkInlineErrors(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"70 NULL; IF 0 THEN WHILE 0 DO GOTO fehlt", "Zeile 70: Marke FEHLT fehlt"},
		{"80 IF 0 THEN FOR i:=1 TO 2 DO RESTORE fehlt", "Zeile 80: Marke FEHLT fehlt"},
		{"90 NULL; IF 0 THEN WHILE 0 DO EXIT", "Zeile 90: EXIT außerhalb von LOOP"},
		{"20 ziel:\n60 NULL; IF 0 THEN ziel:", "Zeile 60: Marke ZIEL ist schon vergeben"},
		{"20 ziel:\n30 PROC p\n75 NULL; IF 0 THEN GOTO ziel\n90 ENDPROC", "Zeile 75: GOTO verlässt P"},
		{"45 IF 0 THEN GOTO ziel\n60 PROC p\n70 IF 0 THEN ziel:\n80 ENDPROC", "Zeile 45: GOTO verlässt das Hauptprogramm"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			lines, err := program.ParseSource("10 NULL\n" + tc.src)
			require.NoError(t, err)
			_, err = compile(lines)
			require.EqualError(t, err, tc.want)
		})
	}
}
