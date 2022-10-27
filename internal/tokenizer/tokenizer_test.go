package tokenizer

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

var tests = []struct {
	src      string
	response []any
	err      error
}{
	{
		src:      "load \"test.sym\", 8",
		response: []any{LOAD, "\"test.sym\"", 8},
		err:      nil,
	},
	{
		src:      "load \"test.sym\"",
		response: []any{LOAD, "\"test.sym\""},
		err:      nil,
	},
	{
		src:      "10 exit ,-1, \"Hurz\" muckefuck",
		response: []any{LineNumber(10), EXIT, NNG, -1, "\"Hurz\"", "muckefuck"},
		err:      nil,
	},
	{
		src:      "exit ,-1",
		response: []any{EXIT, NNG, -1},
		err:      nil,
	},
	{
		src:      "exit -1",
		response: []any{EXIT, -1},
		err:      nil,
	},
	{
		src:      "exit",
		response: []any{EXIT},
		err:      nil,
	},
}

func TestTokenizer(t *testing.T) {
	ast := assert.New(t)
	for _, t := range tests {
		fmt.Printf("testing string: %s\r\n", t.src)
		ts, err := Tokenize(t.src)
		ast.Nil(err)
		ast.NotNil(ts)
		ast.Equal(len(t.response), len(ts))
		ast.Equal(t.response, ts)
	}
}
