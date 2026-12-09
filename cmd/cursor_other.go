//go:build !windows

package main

func setBlockCursor() func() {
	return func() {}
}
