//go:build windows

package runtime

import (
	"os"
	"syscall"
)

var cancelIoEx = syscall.NewLazyDLL("kernel32.dll").NewProc("CancelIoEx")

func interruptFile(f *os.File) {
	if f == nil {
		return
	}
	_, _, _ = cancelIoEx.Call(f.Fd(), 0)
}

func resumeFile(f *os.File) {}
