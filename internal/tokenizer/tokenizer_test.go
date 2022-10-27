package tokenizer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExitToken(t *testing.T) {
	ast := assert.New(t)

	ts, err := Tokenize("exit")
	ast.Nil(err)
	ast.NotNil(ts)
	ast.Equal(1, len(ts))
	ast.Equal(EXIT, ts[0])
}
