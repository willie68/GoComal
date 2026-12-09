//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

type consoleCursorInfo struct {
	size    uint32
	visible int32
}

// setBlockCursor schaltet den Konsolencursor auf einen blinkenden Block.
// Die Rückgabe stellt die vorherige Form wieder her.
func setBlockCursor() func() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getInfo := kernel32.NewProc("GetConsoleCursorInfo")
	setInfo := kernel32.NewProc("SetConsoleCursorInfo")

	h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil || h == 0 {
		return func() {}
	}
	var old consoleCursorInfo
	r, _, _ := getInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&old)))
	if r == 0 {
		return func() {}
	}
	block := consoleCursorInfo{size: 100, visible: 1}
	if r, _, _ = setInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&block))); r == 0 {
		return func() {}
	}
	return func() {
		setInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&old)))
	}
}
