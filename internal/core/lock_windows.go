//go:build windows

package core

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// The locked byte sits far past any real content because Windows byte-range
// locks are mandatory and would otherwise block readers of the PID in the file.
const lockOffset = 1 << 30

func tryLockFile(file *os.File) (bool, error) {
	overlapped := &windows.Overlapped{Offset: lockOffset}
	err := windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, overlapped)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) || errors.Is(err, windows.ERROR_IO_PENDING) {
		return false, nil
	}
	return false, err
}

func unlockFile(file *os.File) {
	overlapped := &windows.Overlapped{Offset: lockOffset}
	_ = windows.UnlockFileEx(windows.Handle(file.Fd()), 0, 1, 0, overlapped)
}
