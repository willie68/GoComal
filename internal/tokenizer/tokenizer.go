package tokenizer

import (
	"strconv"
	"strings"
)

type LineNumber int

type Number int

const (
	NNG Number = iota // no number given
)

type Operator int

const (
	OP_PLUS     Operator = iota // +
	OP_MINUS                    // -
	OP_DIVISION                 // /
	OP_MUL                      // *
	OP_POWER                    // ^
	OP_DIV                      // DIV
	OP_MOD                      // MOD
	OP_IN                       // IN
	OP_AND                      // AND
	OP_OR                       // OR
	OP_GT                       // >
	OP_LT                       // <
	OP_NOT                      // !
	OP_EQUAL                    // =
	OP_GE                       // >=
	OP_LE                       // <=
	OP_UE                       // <>
)

type Token int

const (
	ABS Token = iota
	AND
	APPEND
	ATN
	CASE
	CHR
	COS
	CLOSE
	CLOSED
	DATA
	DIM
	DIV
	DO
	ELIF
	ELSE
	ENDCASE
	ENDFUNC
	ENDPROC
	ENDWHILE
	EOD
	EOF
	EXEC
	EXP
	FALSE
	FILE
	FIX
	FLOAT
	FOR
	FUNC
	GOTO
	IF
	IMPORT
	IN
	INT
	INPUT
	LEN
	LOG
	MOD
	NEXT
	NOT
	OF
	ON
	OPEN
	OR
	ORD
	OTHERWISE
	PRINT
	PROC
	RANDOM
	RANDOMIZE
	READ
	READONLY
	REF
	REPEAT
	RESTORE
	RETURN
	RND
	ROUND
	ROUNDEVEN
	SGN
	SIN
	SQR
	STEP
	STOP
	STR
	TAB
	TAN
	THEN
	TO
	TRUE
	UNTIL
	USING
	VAL
	WHEN
	WHILE
	WRITE
	WRITEONLY
	// interactive commands
	AUTO
	DEL
	LIST
	LOAD
	MERGE
	NEW
	PAGE
	RENUM
	RUN
	SCAN
	// extension by me
	EXIT
	PEEK
	POKE
	SYS
)

var tokens = []string{"ABS", "AND", "APPEND", "ATN",
	"CASE", "CHR", "COS", "CLOSE", "CLOSED",
	"DATA", "DIM", "DIV", "DO",
	"ELIF", "ELSE", "ENDCASE", "ENDFUNC", "ENDPROC", "ENDWHILE", "EOD", "EOF", "EXEC", "EXP",
	"FALSE", "FILE", "FIX", "FLOAT", "FOR", "FUNC",
	"GOTO",
	"IF", "IMPORT", "IN", "INT", "INPUT",
	"LEN", "LOG",
	"MOD",
	"NEXT", "NOT",
	"OF", "ON", "OPEN", "OR", "ORD", "OTHERWISE",
	"PRINT", "PROC",
	"RANDOM", "RANDOMIZE", "READ", "READONLY", "REF", "REPEAT", "RESTORE", "RETURN", "RND", "ROUND", "ROUNDEVEN",
	"SGN", "SIN", "SQR", "STEP", "STOP", "STR",
	"TAB", "TAN", "THEN", "TO", "TRUE",
	"UNTIL", "USING",
	"VAL",
	"WHEN", "WHILE", "WRITE", "WRITEONLY",
	// interactive commands
	"AUTO", "DEL", "LIST", "LOAD", "MEW", "MERGE", "PAGE", "RENUM", "RUN", "SCAN",
	// extension by me
	"EXIT", "PEEK", "POKE", "SYS",
}

func (t Token) String() string {
	return tokens[t]
}

func IsToken(str string) (Token, bool) {
	for x, t := range tokens {
		if t == strings.ToUpper(str) {
			return Token(x), true
		}
	}
	return -1, false
}

func Tokenize(line string) ([]any, error) {
	if line == "" {
		return []any{}, nil
	}
	line = strings.ReplaceAll(line, "\r", "")
	line = strings.ReplaceAll(line, "\n", "")

	strs := strings.Split(line, " ")
	anys := make([]any, 0)
	for x, st := range strs {
		st = strings.TrimSpace(st)
		t, ok := IsToken(st)
		if ok {
			anys = append(anys, t)
			continue
		}
		// remove ending ","
		st = strings.TrimSuffix(st, ",")
		// processing prefix ","
		if strings.HasPrefix(st, ",") {
			st = strings.TrimPrefix(st, ",")
			if x == 0 {
				anys = append(anys, NNG)
			} else {
				switch anys[x-1].(type) {
				case Token:
					anys = append(anys, NNG)
				}
			}
		}
		i, err := strconv.Atoi(st)
		if err == nil {
			// if this is the first part in the line, than this is a line number
			if x == 0 {
				anys = append(anys, LineNumber(i))
				continue
			}
			anys = append(anys, i)
			continue
		}
		f, err := strconv.ParseFloat(st, 32)
		if err == nil {
			anys = append(anys, f)
			continue
		}
		anys = append(anys, st)
	}
	return anys, nil
}
