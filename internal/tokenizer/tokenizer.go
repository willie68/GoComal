package tokenizer

import "strings"

type Token int

const (
	EXIT Token = 0
)

var tokens = []string{"exit"}

func (t Token) String() string {
	return tokens[t]
}

func IsToken(str string) (Token, bool) {
	for x, t := range tokens {
		if t == strings.ToLower(str) {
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
	for _, st := range strs {
		t, ok := IsToken(st)
		if ok {
			anys = append(anys, t)
		} else {
			anys = append(anys, st)
		}
	}
	return anys, nil
}
