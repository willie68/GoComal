package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseArgs(t *testing.T) {
	opt, err := parseArgs(nil)
	require.NoError(t, err)
	assert.Empty(t, opt.path)
	assert.False(t, opt.run)

	opt, err = parseArgs([]string{"examples/hello.cml"})
	require.NoError(t, err)
	assert.Equal(t, "examples/hello.cml", opt.path)
	assert.False(t, opt.run)

	opt, err = parseArgs([]string{"-run", "examples/hello.cml"})
	require.NoError(t, err)
	assert.Equal(t, "examples/hello.cml", opt.path)
	assert.True(t, opt.run)

	opt, err = parseArgs([]string{"-run", "-v", "examples/hello.cml"})
	require.NoError(t, err)
	assert.True(t, opt.run)
	assert.True(t, opt.verbose)

	opt, err = parseArgs([]string{"--verbose", "--run", "examples/hello.cml"})
	require.NoError(t, err)
	assert.True(t, opt.verbose)

	opt, err = parseArgs([]string{"-r", "examples/hello.cml"})
	require.NoError(t, err)
	assert.True(t, opt.run)

	opt, err = parseArgs([]string{"-check", "examples/data.cml"})
	require.NoError(t, err)
	assert.Equal(t, "examples/data.cml", opt.path)
	assert.True(t, opt.check)
	assert.False(t, opt.run)

	opt, err = parseArgs([]string{"-c", "-v", "examples/data.cml"})
	require.NoError(t, err)
	assert.True(t, opt.check)
	assert.True(t, opt.verbose)

	opt, err = parseArgs([]string{"examples/data.cml", "--check"})
	require.NoError(t, err)
	assert.True(t, opt.check)

	_, err = parseArgs([]string{"-check"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Programmdatei")

	_, err = parseArgs([]string{"-run", "-check", "examples/data.cml"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "schließen sich aus")

	opt, err = parseArgs([]string{"examples/hello.cml", "--run"})
	require.NoError(t, err)
	assert.True(t, opt.run)

	_, err = parseArgs([]string{"-h"})
	require.ErrorIs(t, err, errHelp)

	_, err = parseArgs([]string{"-run"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Programmdatei")

	_, err = parseArgs([]string{"a.cml", "b.cml"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nur eine")

	_, err = parseArgs([]string{"-x"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unbekannter Schalter")
}
