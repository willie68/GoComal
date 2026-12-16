//go:build !windows

package runtime

import (
	"os"
	"time"
)

func interruptFile(f *os.File) {
	if f == nil {
		return
	}
	_ = f.SetReadDeadline(time.Now())
}

func resumeFile(f *os.File) {
	if f == nil {
		return
	}
	_ = f.SetReadDeadline(time.Time{})
}
